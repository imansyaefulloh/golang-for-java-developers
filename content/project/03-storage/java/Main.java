import java.util.NoSuchElementException;
import java.util.concurrent.Executors;

public class Main {
    public static void main(String[] args) {
        LinkStore store = new MemoryStore();
        store.add("k3X9aQz", "https://go.dev/doc");
        try {
            store.add("k3X9aQz", "https://go.dev");
        } catch (IllegalArgumentException e) {
            System.out.println("Second add: " + e.getMessage());
        }
        try {
            store.visit("missing");
        } catch (NoSuchElementException e) {
            System.out.println("Unknown code: " + e.getMessage());
        }

        try (var threads = Executors.newVirtualThreadPerTaskExecutor()) {
            for (int i = 0; i < 99; i++) {
                threads.submit(() -> store.visit("k3X9aQz"));
            }
        }
        var link = store.visit("k3X9aQz");
        System.out.println(link.url() + " has " + link.visits() + " visits");
    }
}
