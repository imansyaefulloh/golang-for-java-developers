import static java.util.stream.Collectors.joining;

import java.util.List;

public class Main {
    record Gallery(String title, List<String> photos) {}

    static String photos(Gallery g) {
        if (g.photos().isEmpty()) {
            return "<p>There are no photos yet.</p>";
        }
        var items = g.photos().stream()
                .map(photo -> "  <li>" + photo + "</li>\n")
                .collect(joining());
        return """
                <p>Photos: %d</p>
                <ol>
                %s</ol>""".formatted(
                        g.photos().size(), items);
    }

    static String page(Gallery g) {
        return """
                <h1>%s</h1>
                %s
                """.formatted(g.title(), photos(g));
    }

    public static void main(String[] args) {
        var galleries = List.of(
                new Gallery("A day at the sea",
                        List.of("Boats", "Sand")),
                new Gallery("Birthday", List.of()));
        for (var g : galleries) {
            System.out.print(page(g));
        }
    }
}
