import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

/** Holds values of one type. */
class Stack<T> {
    private final List<T> items = new ArrayList<>();

    void push(T item) {
        items.add(item);
    }

    /** Returns the newest value, if there is one. */
    Optional<T> pop() {
        if (items.isEmpty()) return Optional.empty();
        return Optional.of(items.removeLast());
    }
}

public class Main {
    /** Works for all types that have an order. */
    static <T extends Comparable<T>> T largest(List<T> all) {
        T best = all.getFirst();
        for (T other : all) {
            if (other.compareTo(best) > 0) best = other;
        }
        return best;
    }

    public static void main(String[] args) {
        System.out.println("Largest number: "
                + largest(List.of(17, 42, 8)));
        System.out.println("Last one: "
                + largest(List.of("mango", "plum", "kiwi")));

        var plates = new Stack<String>();
        plates.push("blue");
        plates.push("red");
        for (var plate = plates.pop(); plate.isPresent();
                plate = plates.pop()) {
            System.out.println("Washing " + plate.get());
        }
    }
}
