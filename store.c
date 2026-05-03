#include <string.h>
#include "store.h"

static char stored_key[256];
static char stored_value[256];

void set_value(char* key, char* value) {
    strcpy(stored_key, key);
    strcpy(stored_value, value);
}

char* get_value(char* key) {
    if (strcmp(stored_key, key) == 0) {
        return stored_value;
    }
    return NULL;
}