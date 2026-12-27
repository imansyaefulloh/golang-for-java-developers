import java.net.URI;
import java.net.URISyntaxException;

class UrlCheck {
    private static final int MAX_LENGTH = 2048;

    /** Throws an exception if the app doesn't shorten this URL. */
    static void check(String url) {
        if (url.isEmpty()) {
            throw new IllegalArgumentException("url is missing");
        }
        if (url.length() > MAX_LENGTH) {
            throw new IllegalArgumentException("url is longer than 2048 characters");
        }
        URI uri;
        try {
            uri = new URI(url);
        } catch (URISyntaxException e) {
            throw new IllegalArgumentException("url can't be read");
        }
        if (!"http".equalsIgnoreCase(uri.getScheme()) && !"https".equalsIgnoreCase(uri.getScheme())) {
            throw new IllegalArgumentException("url must start with http:// or https://");
        }
        if (uri.getHost() == null) {
            throw new IllegalArgumentException("url has no host");
        }
    }
}
