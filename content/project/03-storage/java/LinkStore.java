interface LinkStore {
    record Link(String code, String url, long visits) {}

    void add(String code, String url);

    Link visit(String code);
}
