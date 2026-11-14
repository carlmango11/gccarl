#define va_arg(ap, Type) (*(Type *)((ap += sizeof(Type)) - sizeof(Type)))

void main() {
    char *args;
    int x = (args += 4) - 4;
}