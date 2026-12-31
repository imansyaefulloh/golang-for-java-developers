import java.util.List;
import java.util.concurrent.Callable;
import java.util.concurrent.Executors;

public class Main {
    static final ThreadLocal<String> USER =
            ThreadLocal.withInitial(() -> "nobody");

    static String handle() {
        return "hello, " + load();
    }

    // load is far away from the start of the request.
    static String load() {
        return USER.get();
    }

    static Callable<String> request(String name) {
        return () -> {
            USER.set(name);
            try {
                return handle();
            } finally {
                USER.remove(); // The thread is used again.
            }
        };
    }

    public static void main(String[] args) throws Exception {
        System.out.println(handle());

        try (var pool = Executors.newFixedThreadPool(2)) {
            var requests = List.of(
                    request("dewi"), request("budi"));
            for (var answer : pool.invokeAll(requests)) {
                System.out.println(answer.get());
            }

            // Work in another thread
            USER.set("citra");
            var done = pool.submit(() -> handle());
            System.out.println(
                    "in the background: " + done.get());
        }
    }
}
