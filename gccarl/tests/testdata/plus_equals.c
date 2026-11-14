int main() {
    int x = 2;
    int res = x += 3;

    assert(5, res);
    assert(5, x);
}