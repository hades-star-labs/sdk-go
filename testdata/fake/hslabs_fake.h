// The stand-in's own functions, for the Go bindings' tests: what the last call was given, and what the next answers.
#ifndef HSLABS_FAKE_H
#define HSLABS_FAKE_H

#include <hslabs.h>

#define HSLABS_FAKE_MAX_ARGS 16

/** The last order or call: its name (the C function's, without "hslabs_"), its integer arguments in order, its text
 * argument, and send. */
typedef struct hslabs_fake_call {
    char name[64];
    long long args[HSLABS_FAKE_MAX_ARGS];
    int count;
    char text[128];
    int send;
} hslabs_fake_call;

const hslabs_fake_call *hslabs_fake_last(void);
/** What the next orders and calls answer: the result (HSLABS_PLANNED is HSLABS_SENT for an order sent), its reason
 * and the reason's text id. */
void hslabs_fake_answer(hslabs_result result, const char *reason, const char *reason_id);
/** Runs the send gate set, if any, on a message with these values; -1 with none set. */
int hslabs_fake_gate(int type, const char *name, const char *command, int target);
/* Calls the message listener set with a message; -1 with none set. */
int hslabs_fake_listen(int from_server, int type, const char *name, const uint8_t *bytes, int size, int wire_bytes,
                    int withheld);
/** Writes a line to the log set, if any. */
void hslabs_fake_log(const char *line, int from_client);
/** How often the stop callback of the last link or account call was asked, and whether it asked to stop. */
int hslabs_fake_stopped(void);

#endif
