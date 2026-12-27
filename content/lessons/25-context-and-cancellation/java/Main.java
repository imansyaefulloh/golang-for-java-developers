import java.time.Duration;

public class Main {
    /** Needs 200 milliseconds, but stops if interrupted. */
    static void scan() throws InterruptedException {
        Thread.sleep(200);
    }

    static void scanBook(int pages) {
        int done = 0;
        try {
            while (done < pages) {
                scan();
                done++;
                System.out.println("Scanned page " + done);
            }
            System.out.println("Pages finished: " + done);
        } catch (InterruptedException e) {
            System.out.println("Pages finished: " + done);
            System.out.println("The library closes");
        }
    }

    public static void main(String[] args) throws Exception {
        var scanner = Thread.startVirtualThread(
                () -> scanBook(10));
        if (!scanner.join(Duration.ofMillis(500))) {
            scanner.interrupt();
        }
        scanner.join();
    }
}
