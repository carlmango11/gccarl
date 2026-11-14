int main() {
    int x = 4;
    int *p = &x;
    long int addr = (long int)p;

    assert(addr, p);

    p = p + 2;

    assert(addr + 8, p);
}