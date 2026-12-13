void main() {
    int res = 4;
    int ret = res++;

    assert(5, res);
    assert(4, ret);

    ret = res--;

    assert(4, res);
    assert(5, ret);
}