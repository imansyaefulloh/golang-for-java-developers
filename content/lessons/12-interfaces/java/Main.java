import java.util.Comparator;
import java.util.List;

/** Anything that can name a price. */
interface Delivery {
    int price(int km);
}

record Bike() implements Delivery {
    public int price(int km) { return 2 + km; }
    @Override public String toString() { return "bike"; }
}

record Post(int stamp) implements Delivery {
    public int price(int km) { return stamp; }
    @Override public String toString() { return "post"; }
}

public class Main {
    static Delivery cheapest(int km, List<Delivery> options) {
        return options.stream()
                .min(Comparator.comparing(o -> o.price(km)))
                .orElseThrow();
    }

    public static void main(String[] args) {
        List<Delivery> options =
                List.of(new Bike(), new Post(9));
        for (int km : List.of(3, 12)) {
            Delivery best = cheapest(km, options);
            System.out.println(km + " km by " + best
                    + " for " + best.price(km));
        }
    }
}
