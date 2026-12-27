import bank.Account;
import java.util.concurrent.Executors;

public class Main {
    public static void main(String[] args) throws Exception {
        try (var executor = Executors.newVirtualThreadPerTaskExecutor()) {
            var balance = executor.submit(() -> new Account(40).deposit(2));
            System.out.println("Java works: " + balance.get() + " → ✓");
        }
    }
}
