// WebView2's event subscription token ABI. Zig's MinGW headers omit this
// Windows SDK header; no SDK functions or implementation are needed here.
#ifndef GASSCOPE_EVENT_TOKEN_H
#define GASSCOPE_EVENT_TOKEN_H
#include <windows.h>
typedef struct EventRegistrationToken {
    INT64 value;
} EventRegistrationToken;
#endif
