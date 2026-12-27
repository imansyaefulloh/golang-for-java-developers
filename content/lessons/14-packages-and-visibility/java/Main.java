import shop.Cart;

public class Main {
    public static void main(String[] args) {
        var cart = new Cart("Rani");
        cart.add("green tea");
        cart.add("black tea");
        cart.add("coffee");

        System.out.println(
                cart.customer() + " pays " + cart.total());
    }
}
