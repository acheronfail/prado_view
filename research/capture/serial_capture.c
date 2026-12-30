// macOS dyld interposer for the serial device explicitly selected by the user.
// It observes Wine's native I/O; all calls and bytes are passed through unchanged.
// Build for x86_64 because the bundled Wine runtime runs under Rosetta.
#define _DARWIN_C_SOURCE
#include <sys/types.h>
#include <sys/uio.h>
#include <sys/ioctl.h>
#include <termios.h>
#include <fcntl.h>
#include <unistd.h>
#include <errno.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <stdarg.h>
#include <limits.h>

#define INTERPOSE(replacement,original) \
 __attribute__((used)) static struct { const void *replacement; const void *original; } \
 interpose_##original __attribute__((section("__DATA,__interpose"))) = \
 { (const void *)(unsigned long)&replacement, (const void *)(unsigned long)&original }

static pthread_mutex_t log_lock = PTHREAD_MUTEX_INITIALIZER;
static int log_fd = -1;
static int ready = 0;
// Ignore any libSystem startup I/O before constructors have run.
// No thread-local storage or ioctl interposition is used during dyld startup.
__attribute__((constructor)) static void capture_ready(void) { ready=1; }
static unsigned long sequence = 0;
static long long ns(clockid_t clock) {
 struct timespec t; clock_gettime(clock,&t);
 return (long long)t.tv_sec*1000000000LL+t.tv_nsec;
}
static int matches(int fd) {
 if (!ready || fd < 0) return 0;
 const char *target=getenv("AEB_CAPTURE_DEVICE");
 if (!target || strncmp(target,"/dev/",5)) return 0;
 char path[PATH_MAX];
 return fcntl(fd,F_GETPATH,path)==0 && strcmp(path,target)==0;
}
static void write_log(const char *line,size_t length) {
 if(log_fd<0) {
  const char *prefix=getenv("AEB_CAPTURE_PREFIX");
  if(!prefix)return;
  char path[PATH_MAX];
  if(snprintf(path,sizeof(path),"%s.%d.jsonl",prefix,getpid())>=(int)sizeof(path))return;
  log_fd=open(path,O_WRONLY|O_CREAT|O_EXCL|O_CLOEXEC,0600);
  if(log_fd<0)return;
 }
 while(length) {
  ssize_t n=write(log_fd,line,length);
  if(n<0&&errno==EINTR)continue;
  if(n<=0)break;
  line+=n;length-=(size_t)n;
 }
}
static void event(int fd,const char *kind,const void *data,size_t size,ssize_t result,int error,unsigned long request) {
 int saved=errno;
 if(!matches(fd)){errno=saved;return;}
 pthread_mutex_lock(&log_lock);
 long long epoch=ns(CLOCK_REALTIME),mono=ns(CLOCK_MONOTONIC);
 struct termios t;
 int has_settings=tcgetattr(fd,&t)==0;
 unsigned long long in_speed=has_settings?(unsigned long long)cfgetispeed(&t):0;
 unsigned long long out_speed=has_settings?(unsigned long long)cfgetospeed(&t):0;
 unsigned long flags=has_settings?(unsigned long)t.c_cflag:0;
 unsigned long index=++sequence;
 size_t offset=0;
 do {
  size_t chunk=size-offset;if(chunk>4096)chunk=4096;
  char hex[8193],line[10000];
  const unsigned char *bytes=(const unsigned char *)data;
  const char *digits="0123456789abcdef";
  for(size_t i=0;i<chunk;i++){hex[2*i]=digits[bytes[offset+i]>>4];hex[2*i+1]=digits[bytes[offset+i]&15];}
  hex[2*chunk]=0;
  int n=snprintf(line,sizeof(line),"{\"time_ns\":%lld,\"monotonic_ns\":%lld,\"pid\":%d,\"sequence\":%lu,\"fd\":%d,\"kind\":\"%s\",\"result\":%lld,\"errno\":%d,\"request\":%lu,\"offset\":%zu,\"baud_in\":%llu,\"baud_out\":%llu,\"cflag\":%lu,\"hex\":\"%s\"}\n",epoch,mono,getpid(),index,fd,kind,(long long)result,error,request,offset,in_speed,out_speed,flags,hex);
  if(n>0&&(size_t)n<sizeof(line))write_log(line,(size_t)n);
  offset+=chunk;
 }while(offset<size);
 pthread_mutex_unlock(&log_lock);
 errno=saved;
}

static ssize_t observed_read(int fd,void *buf,size_t size) {
 ssize_t n=read(fd,buf,size);int e=errno;
 event(fd,"rx",buf,n>0?(size_t)n:0,n,n<0?e:0,0);errno=e;return n;
}
static ssize_t observed_write(int fd,const void *buf,size_t size) {
 ssize_t n=write(fd,buf,size);int e=errno;
 event(fd,"tx",buf,n>0?(size_t)n:0,n,n<0?e:0,0);errno=e;return n;
}
static ssize_t observed_pread(int fd,void *buf,size_t size,off_t off) {
 ssize_t n=pread(fd,buf,size,off);int e=errno;
 event(fd,"rx",buf,n>0?(size_t)n:0,n,n<0?e:0,0);errno=e;return n;
}
static ssize_t observed_pwrite(int fd,const void *buf,size_t size,off_t off) {
 ssize_t n=pwrite(fd,buf,size,off);int e=errno;
 event(fd,"tx",buf,n>0?(size_t)n:0,n,n<0?e:0,0);errno=e;return n;
}
static int observed_tcsetattr(int fd,int action,const struct termios *settings) {
 int n=tcsetattr(fd,action,settings);int e=errno;
 event(fd,"tcsetattr",NULL,0,n,n<0?e:0,(unsigned long)action);errno=e;return n;
}
INTERPOSE(observed_read,read);
INTERPOSE(observed_write,write);
INTERPOSE(observed_pread,pread);
INTERPOSE(observed_pwrite,pwrite);
INTERPOSE(observed_tcsetattr,tcsetattr);
