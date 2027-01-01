import java.util.List;

record Address(String name, List<String> lines) {
    static class Incomplete extends RuntimeException {
        Incomplete() {
            super("a name and a line are needed");
        }
    }

    /** Reads an address. The first line is the name. */
    static Address read(String text) {
        List<String> lines = text.lines()
                .map(String::strip)
                .filter(line -> !line.isEmpty())
                .toList();
        if (lines.size() < 2) throw new Incomplete();
        return new Address(lines.getFirst(),
                lines.subList(1, lines.size()));
    }
}
