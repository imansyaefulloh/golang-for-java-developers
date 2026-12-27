import java.util.List;
import java.util.concurrent.Callable;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

public class Main {
    /** Asks a taxi company. The answer comes later. */
    static Callable<String> call(String company, int millis) {
        return () -> {
            Thread.sleep(millis);
            return company;
        };
    }

    /** Takes the first answer, but doesn't wait forever. */
    static void order(int blue, int green) throws Exception {
        try (var calls =
                Executors.newVirtualThreadPerTaskExecutor()) {
            var both = List.of(
                    call("Blue", blue), call("Green", green));
            String company = calls.invokeAny(
                    both, 500, TimeUnit.MILLISECONDS);
            System.out.println(company + " is coming");
        } catch (TimeoutException e) {
            System.out.println("Nobody answers, so we walk");
        }
    }

    public static void main(String[] args) throws Exception {
        order(100, 300);
        order(400, 200);
        order(900, 800);
    }
}
