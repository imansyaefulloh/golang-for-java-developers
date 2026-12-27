import java.util.HashMap;
import java.util.Map;
import java.util.NoSuchElementException;

class MemoryStore implements LinkStore {
    private final Map<String, Link> links = new HashMap<>();

    @Override
    public synchronized void add(String code, String url) {
        if (links.containsKey(code)) {
            throw new IllegalArgumentException("code is already taken");
        }
        links.put(code, new Link(code, url, 0));
    }

    @Override
    public synchronized Link visit(String code) {
        var link = links.get(code);
        if (link == null) {
            throw new NoSuchElementException("link not found");
        }
        link = new Link(code, link.url(), link.visits() + 1);
        links.put(code, link);
        return link;
    }
}
