int main() {
    int i = 0;
    for (i = 0; i < 5; i++) {
        if (i == 3) {
            break;
        }
    }

    assert(3, i);

    int res = 0;
    i = 0;
    for (i = 0; i < 5; i++) {
        if (i < 3) {
            continue;
        }

        res++;
    }

    assert(2, res);
}