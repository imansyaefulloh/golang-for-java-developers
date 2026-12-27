import java.util.List;
import java.util.concurrent.Executors;
import java.util.concurrent.LinkedBlockingQueue;

public class Main {
    record Station(String city, int millis, int celsius) {}

    static String ask(Station s) throws InterruptedException {
        Thread.sleep(s.millis()); // a slow answer
        return s.city() + ": " + s.celsius() + " °C";
    }

    public static void main(String[] args) throws Exception {
        var stations = List.of(
                new Station("Bandung", 400, 24),
                new Station("Jakarta", 200, 31),
                new Station("Malang", 300, 22));

        long start = System.nanoTime();
        var answers = new LinkedBlockingQueue<String>();
        try (var tasks =
                Executors.newVirtualThreadPerTaskExecutor()) {
            for (var station : stations) {
                tasks.submit(() -> answers.add(ask(station)));
            }
            for (int i = 0; i < stations.size(); i++) {
                System.out.println(answers.take());
            }
        }

        long took = (System.nanoTime() - start) / 1_000_000;
        System.out.println("Below 900 ms: " + (took < 900));
    }
}
