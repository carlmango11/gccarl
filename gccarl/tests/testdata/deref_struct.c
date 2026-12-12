struct Point {
    int x;
    int y;
    int z;
    int a;
    int b;
}

int main() {
    struct Point p = {1, 2, 3, 4, 5};
    struct Point *pp = &p;
    struct Point deref = *pp;

    p.x = 4;
    p.y = 5;
    p.z = 6;
    p.a = 7;
    p.b = 8;

    deref.x = 14;
    deref.y = 15;
    deref.z = 16;
    deref.a = 17;
    deref.b = 18;

    assert(4, p.x);
    assert(5, p.y);
    assert(6, p.z);
    assert(7, p.a);
    assert(8, p.b);

    assert(14, deref.x);
    assert(15, deref.y);
    assert(16, deref.z);
    assert(17, deref.a);
    assert(18, deref.b);
}
