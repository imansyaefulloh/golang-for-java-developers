package shop;

/** What a customer wants to buy. */
public class Cart {
    private final String customer;
    private int total;

    public Cart(String customer) {
        this.customer = customer;
    }

    /** Puts a product into the cart, if the shop has it. */
    public void add(String product) {
        Integer price = Prices.ALL.get(product);
        if (price == null) {
            System.out.println("We don't sell " + product);
            return;
        }
        total += price;
    }

    public String customer() { return customer; }

    public int total() { return total; }
}
