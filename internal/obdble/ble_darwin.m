//go:build darwin && cgo

#import <Foundation/Foundation.h>
#import <CoreBluetooth/CoreBluetooth.h>
#include <string.h>

@interface OBDLink : NSObject<CBCentralManagerDelegate, CBPeripheralDelegate> {
@public
    NSCondition *condition;
    dispatch_queue_t queue;
    CBCentralManager *central;
    CBPeripheral *peripheral;
    CBCharacteristic *tx;
    NSMutableData *input;
 NSMutableDictionary *devices;
    NSString *name;
    NSString *failure;
    BOOL ready, writing, closing;
}
- (void)fail:(NSString *)message;
@end

@implementation OBDLink
- (id)init {
    if ((self = [super init])) {
        condition = [NSCondition new];
        input = [NSMutableData new];
 devices = [NSMutableDictionary new];
        queue = dispatch_queue_create("au.pradoview.obd-ble", DISPATCH_QUEUE_SERIAL);
    }
    return self;
}
- (void)fail:(NSString *)message {
    [condition lock];
    if (!failure) failure = [message copy];
    [condition broadcast];
    [condition unlock];
}
- (void)centralManagerDidUpdateState:(CBCentralManager *)manager {
    if (closing) return;
    if (manager.state == CBManagerStatePoweredOn) {
        if (!name) { [condition lock]; ready=YES; [condition unlock]; }
        [manager scanForPeripheralsWithServices:@[[CBUUID UUIDWithString:@"FFF0"]] options:nil];
    } else if (manager.state == CBManagerStateUnauthorized) {
        [self fail:@"Allow Prado View in System Settings → Privacy & Security → Bluetooth."];
    } else if (manager.state == CBManagerStatePoweredOff) {
        [self fail:@"Turn on Bluetooth to scan for adapters."];
    } else if (manager.state != CBManagerStateUnknown && manager.state != CBManagerStateResetting) {
        [self fail:[NSString stringWithFormat:@"Bluetooth unavailable (state %ld); check Bluetooth power and permission", (long)manager.state]];
    }
}
- (void)centralManager:(CBCentralManager *)manager didDiscoverPeripheral:(CBPeripheral *)device advertisementData:(NSDictionary *)advertisement RSSI:(NSNumber *)rssi {
    NSString *localName = advertisement[CBAdvertisementDataLocalNameKey];
    if (!name && !closing) {
        [condition lock];
        devices[device.identifier.UUIDString] = @{ @"id":device.identifier.UUIDString, @"name":localName ?: device.name ?: @"OBD adapter", @"rssi":rssi };
        [condition unlock];
        return;
    }
    if (closing || peripheral || !([device.name isEqualToString:name] || [localName isEqualToString:name] || [device.identifier.UUIDString caseInsensitiveCompare:name] == NSOrderedSame)) return;
    peripheral = [device retain];
    peripheral.delegate = self;
    [manager stopScan];
    [manager connectPeripheral:peripheral options:nil];
}
- (void)centralManager:(CBCentralManager *)manager didConnectPeripheral:(CBPeripheral *)device {
    [device discoverServices:@[[CBUUID UUIDWithString:@"FFF0"]]];
}
- (void)centralManager:(CBCentralManager *)manager didFailToConnectPeripheral:(CBPeripheral *)device error:(NSError *)error {
    [self fail:[NSString stringWithFormat:@"Connection failed: %@", error.localizedDescription ?: @"unknown error"]];
}
- (void)centralManager:(CBCentralManager *)manager didDisconnectPeripheral:(CBPeripheral *)device error:(NSError *)error {
    if (!closing) [self fail:[NSString stringWithFormat:@"Disconnected: %@", error.localizedDescription ?: @"adapter closed the connection"]];
}
- (void)peripheral:(CBPeripheral *)device didDiscoverServices:(NSError *)error {
    if (error || device.services.count != 1) { [self fail:@"OBD-AUS FFF0 service unavailable"]; return; }
    [device discoverCharacteristics:@[[CBUUID UUIDWithString:@"FFF1"], [CBUUID UUIDWithString:@"FFF2"]] forService:device.services.firstObject];
}
- (void)peripheral:(CBPeripheral *)device didDiscoverCharacteristicsForService:(CBService *)service error:(NSError *)error {
    if (error) { [self fail:error.localizedDescription]; return; }
    CBCharacteristic *rx = nil;
    for (CBCharacteristic *characteristic in service.characteristics) {
        if ([characteristic.UUID isEqual:[CBUUID UUIDWithString:@"FFF1"]]) rx = characteristic;
        if ([characteristic.UUID isEqual:[CBUUID UUIDWithString:@"FFF2"]]) tx = characteristic;
    }
    if (!rx || !(rx.properties & CBCharacteristicPropertyNotify) || !tx || !(tx.properties & CBCharacteristicPropertyWrite)) {
        [self fail:@"OBD-AUS FFF1 notify / FFF2 write characteristics unavailable"]; return;
    }
    [device setNotifyValue:YES forCharacteristic:rx];
}
- (void)peripheral:(CBPeripheral *)device didUpdateNotificationStateForCharacteristic:(CBCharacteristic *)characteristic error:(NSError *)error {
    if (error || !characteristic.isNotifying) { [self fail:error.localizedDescription ?: @"Cannot subscribe to OBD-AUS replies"]; return; }
    [condition lock]; ready = YES; [condition broadcast]; [condition unlock];
}
- (void)peripheral:(CBPeripheral *)device didUpdateValueForCharacteristic:(CBCharacteristic *)characteristic error:(NSError *)error {
    if (error) { [self fail:error.localizedDescription]; return; }
    [condition lock];
    if (input.length + characteristic.value.length > 65536) {
        [condition unlock]; [self fail:@"OBD receive buffer exceeded 64 KiB"]; return;
    }
    [input appendData:characteristic.value];
    [condition broadcast]; [condition unlock];
}
- (void)peripheral:(CBPeripheral *)device didWriteValueForCharacteristic:(CBCharacteristic *)characteristic error:(NSError *)error {
    if (error) { [self fail:error.localizedDescription]; return; }
    [condition lock]; writing = NO; [condition broadcast]; [condition unlock];
}
- (void)dealloc {
    [central release]; [peripheral release]; [input release];
    [condition release]; [name release]; [failure release]; [devices release];
    dispatch_release(queue);
    [super dealloc];
}
@end

void *obd_ble_start(const char *name) {
    @autoreleasepool {
        OBDLink *link = [OBDLink new];
        if (name) link->name = [[NSString alloc] initWithUTF8String:name];
        dispatch_sync(link->queue, ^{
            link->central = [[CBCentralManager alloc] initWithDelegate:link queue:link->queue options:nil];
        });
        return link;
    }
}
int obd_ble_ready(void *handle) {
    OBDLink *link = handle;
    [link->condition lock];
    int result = link->failure ? -1 : (link->ready ? 1 : 0);
    [link->condition unlock];
    return result;
}
int obd_ble_read(void *handle, void *buffer, int length) {
    @autoreleasepool {
        OBDLink *link = handle;
        [link->condition lock];
        if (!link->input.length && !link->failure) [link->condition waitUntilDate:[NSDate dateWithTimeIntervalSinceNow:0.1]];
        int count = (int)MIN((NSUInteger)length, link->input.length);
        if (count) {
            memcpy(buffer, link->input.bytes, count);
            [link->input replaceBytesInRange:NSMakeRange(0, count) withBytes:NULL length:0];
        } else if (link->failure) count = -1;
        [link->condition unlock];
        return count;
    }
}
int obd_ble_write(void *handle, const void *buffer, int length) {
    @autoreleasepool {
        OBDLink *link = handle;
        NSData *data = [NSData dataWithBytes:buffer length:length];
        [link->condition lock];
        if (link->failure) { [link->condition unlock]; return -1; }
        link->writing = YES;
        [link->condition unlock];
        dispatch_sync(link->queue, ^{
            if (data.length > [link->peripheral maximumWriteValueLengthForType:CBCharacteristicWriteWithResponse]) {
                [link fail:@"OBD command exceeds Bluetooth write size"]; return;
            }
            [link->peripheral writeValue:data forCharacteristic:link->tx type:CBCharacteristicWriteWithResponse];
        });
        [link->condition lock];
        NSDate *deadline = [NSDate dateWithTimeIntervalSinceNow:5];
        while (link->writing && !link->failure) {
            if (![link->condition waitUntilDate:deadline]) {
                link->failure = [@"Bluetooth write timed out" copy]; break;
            }
        }
        int result = link->failure ? -1 : length;
        [link->condition unlock];
        return result;
    }
}
void obd_ble_error(void *handle, char *buffer, int length) {
    OBDLink *link = handle;
    [link->condition lock];
    strlcpy(buffer, (link->failure ?: @"Unknown Bluetooth error").UTF8String, length);
    [link->condition unlock];
}
void obd_ble_close(void *handle) {
    @autoreleasepool {
        OBDLink *link = handle;
        dispatch_sync(link->queue, ^{
            link->closing = YES;
            [link->central stopScan];
            link->peripheral.delegate = nil;
            if (link->peripheral) [link->central cancelPeripheralConnection:link->peripheral];
            link->central.delegate = nil;
        });
        [link release];
    }
}

char *obd_ble_devices(void *handle) {
 @autoreleasepool {
  OBDLink *link=handle;
  [link->condition lock];
  NSData *json=[NSJSONSerialization dataWithJSONObject:link->devices.allValues options:0 error:nil];
  char *result=strdup([[[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding] autorelease].UTF8String);
  [link->condition unlock];
  return result;
 }
}
