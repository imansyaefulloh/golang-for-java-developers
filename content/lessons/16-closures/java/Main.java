import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.function.Supplier;

public class Main {
    /** Returns a function that hands out numbers. */
    static Supplier<String> tickets(String counter) {
        var n = new AtomicInteger(); // an int couldn't change
        return () -> counter + n.incrementAndGet();
    }

    public static void main(String[] args) {
        var next = tickets("A");
        var nextVip = tickets("VIP-");
        System.out.println(next.get() + " " + next.get()
                + " " + nextVip.get() + " " + next.get());

        var names = new ArrayList<String>();
        names.addAll(List.of("Putri", "Al", "Dewi"));
        names.sort(Comparator.comparing(String::length));
        System.out.println("By length: " + names);

        int limit = 4;
        names.removeIf(name -> name.length() > limit);
        System.out.println("Short enough: " + names);
    }
}
