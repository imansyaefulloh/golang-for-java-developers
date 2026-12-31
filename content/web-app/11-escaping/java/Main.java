import java.util.List;

public class Main {
    static String escape(String text) {
        return text.replace("&", "&amp;")
                .replace("<", "&lt;")
                .replace(">", "&gt;")
                .replace("\"", "&#34;")
                .replace("'", "&#39;");
    }

    static String page(String text) {
        var safe = escape(text);
        return """
                <p>%s</p>
                <a href="%s">My website</a>
                """.formatted(safe, safe);
    }

    public static void main(String[] args) {
        var texts = List.of(
                "https://dewi.example/?a=1&b=2",
                "<script>steal()</script>",
                "\"><script>steal()</script>",
                "javascript:steal()");
        for (var text : texts) {
            System.out.println("--- " + text);
            System.out.print(page(text));
        }
    }
}
