public class Main {
    static final String CINEMA = "Moonlight Cinema";
    static final int TICKET_PRICE = 12;

    public static void main(String[] args) {
        String customer = "Dewi";
        var tickets = 3;
        boolean paid = false;

        int total = tickets * TICKET_PRICE;

        System.out.println("Welcome to " + CINEMA);
        System.out.printf("%s booked %d tickets for %d euros%n",
                customer, tickets, total);
        System.out.println("Paid: " + paid);
    }
}
