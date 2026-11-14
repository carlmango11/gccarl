#define va_start(ap, last) ((ap) = (((char *)&(last)) + sizeof(last)))

void main() {
    (&(last)) + sizeof(last);
}