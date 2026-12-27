public class Main {
    record Split(int share, int rest) {}

    /** Adds any number of prices. */
    static int sum(int... prices) {
        int total = 0;
        for (int price : prices) {
            total += price;
        }
        return total;
    }

    /** Returns what each one pays and what is left over. */
    static Split split(int total, int people) {
        return new Split(total / people, total % people);
    }

    public static void main(String[] args) {
        int total = sum(12, 19, 8, 24);
        System.out.println("Total: " + total);

        Split four = split(total, 4);
        System.out.println("Four pay " + four.share());
        System.out.println("Left over: " + four.rest());

        Split three = split(total, 3);
        System.out.println("Three pay " + three.share());
    }
}
