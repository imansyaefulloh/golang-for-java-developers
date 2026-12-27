import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class UrlCheckTest {
    @ParameterizedTest(name = "{0}")
    @CsvSource({
        "https, https://go.dev/doc, ''",
        "empty, '', url is missing",
        "no scheme, go.dev/doc, url must start with http:// or https://",
        "script, javascript:alert(1), url must start with http:// or https://",
        "no host, https:///doc, url has no host",
    })
    void check(String name, String url, String want) {
        var got = "";
        try {
            UrlCheck.check(url);
        } catch (IllegalArgumentException e) {
            got = e.getMessage();
        }
        assertEquals(want, got);
    }
}
