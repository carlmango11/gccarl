#define va_start(ap, last) ((ap) = (((char *)&(last)) + sizeof(last)))

void main() {
    int last = 4;
    char *ap;
    ((ap) = (((char *)&(last)) + sizeof(last)));
}