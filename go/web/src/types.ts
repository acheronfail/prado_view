export type Channel = {id:string;group:number;name:string;petrol:number|null;gas:number|null};
export type Sample = {time:string;rpm:number;mode:string;pressure:number;channels:Channel[];reducer?:number;gas_temp?:number;battery?:number};
export type State = {title?:string;simulated?:boolean;status:string;source:string;device?:string;error?:string;count:number;started:string;session:string;history?:Sample[]};
export const colors:Record<string,string>={A:'#12856b',B:'#3976d2',C:'#ad63cc',E:'#d38819',F:'#da546f',G:'#657a92',D:'#48a9ad',H:'#95684e',I:'#595aba',L:'#9a953b'};
export const channelName=(c:Channel)=>`${c.group}${c.name}`;
export const modeName=(m?:string)=>({gas:'On gas',petrol:'On petrol',waiting:'Switching to gas',inactive:'ECU inactive'}[m??'']??'—');
export const active=(s:string)=>['connecting','recording','stopping'].includes(s);
export const duration=(seconds:number)=>`${String(Math.floor(Math.max(0,seconds)/60)).padStart(2,'0')}:${String(Math.floor(Math.max(0,seconds)%60)).padStart(2,'0')}`;
