import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.BlockingQueue;

public class Main {
    static final String END = "end"; // stands for "closed"

    /** Puts loaves on the shelf, and marks the end. */
    static void bake(int count, BlockingQueue<String> shelf) {
        try {
            for (int i = 1; i <= count; i++) {
                shelf.put("loaf " + i); // waits if full
            }
            shelf.put(END);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    public static void main(String[] args) throws Exception {
        var shelf = new ArrayBlockingQueue<String>(2);
        System.out.println("Places on the shelf: "
                + shelf.remainingCapacity());

        Thread.startVirtualThread(() -> bake(5, shelf));

        int sold = 0;
        String loaf = shelf.take();
        while (!loaf.equals(END)) {
            System.out.println("Sold " + loaf);
            sold++;
            loaf = shelf.take();
        }
        System.out.println("The bakery closes after " + sold);
    }
}
