int main() {
    int x = 2;
    int y = x += 3;

    assert(5, x);
    assert(5, y);
}