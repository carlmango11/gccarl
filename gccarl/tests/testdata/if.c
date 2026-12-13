int main() {
    int x = 10;
    int res = 0;

    if (x == 10) {
        res = 1;
    }

    assert(1, res);

    if (x == 11) {
        res = 2;
    }

    assert(1, res);

    if (x == 11) {
        res = 3;
    } else {
        res = 4;
    }

    assert(4, res);
}