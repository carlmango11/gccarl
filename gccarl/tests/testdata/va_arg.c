#define va_arg(ap, Type) (*(Type *)((ap += sizeof(Type)) - sizeof(Type)))
#define va_start(ap, last) ((ap) = (char *)&(last) + sizeof(last))

typedef char *va_list;

void main() {
    int format = 4;
    va_list args;

    va_start(args, format);
    int x = va_arg(args, int);
}