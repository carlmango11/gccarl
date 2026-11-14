int main() {
    int x = 5;
    int res = x -= 2;

    assert(3, res);
    assert(3, x);
}