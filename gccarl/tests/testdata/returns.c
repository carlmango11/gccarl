int num(int x) {
    if (x == 2) {
        return 5;
    }
    return 8;
}

int main() {
    assert(5, num(2));
}