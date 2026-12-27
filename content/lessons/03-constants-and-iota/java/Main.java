enum Size {
    SMALL(2.5), MEDIUM(3.0), LARGE(3.5);

    final double price; // euros

    Size(double price) {
        this.price = price;
    }
}

public class Main {
    static final int CUPS = 10;

    public static void main(String[] args) {
        for (Size size : Size.values()) {
            System.out.printf("%s: %.2f euros%n",
                    size.name().toLowerCase(), size.price);
        }

        int stamps = CUPS + 1;
        double ten = CUPS * Size.SMALL.price;
        System.out.println("Stamps on the card: " + stamps);
        System.out.printf("Ten small: %.2f euros%n", ten);
    }
}
