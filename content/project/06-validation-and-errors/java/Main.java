import java.util.List;

public class Main {
    public static void main(String[] args) {
        var urls = List.of(
            "https://go.dev/doc",
            "go.dev/doc",
            "javascript:alert(1)",
            "https:///doc",
            "");
        for (var url : urls) {
            try {
                UrlCheck.check(url);
                System.out.println("ok       " + url);
            } catch (IllegalArgumentException e) {
                System.out.println("refused  " + url + ": " + e.getMessage());
            }
        }
    }
}
