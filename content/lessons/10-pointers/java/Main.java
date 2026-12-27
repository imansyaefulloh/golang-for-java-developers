class Book {
    final String title;
    int price;

    Book(String title, int price) {
        this.title = title;
        this.price = price;
    }
}

public class Main {
    static void raise(Book book, int by) {
        book.price += by;
    }

    static int sell(int stock) {
        return stock - 1; // can't change the caller's number
    }

    public static void main(String[] args) {
        Book novel = new Book("Monsoon", 80);
        raise(novel, 10);
        System.out.println("After raising: " + novel.price);

        Book same = novel;
        same.price = 95;
        System.out.println("Second name: " + novel.price);

        Book second = new Book(novel.title, novel.price);
        second.price = 20;
        System.out.println("Both: "
                + novel.price + " " + second.price);

        int stock = 5;
        stock = sell(stock);
        System.out.println("In stock: " + stock);

        Book gift = null;
        System.out.println("No gift yet: " + (gift == null));
    }
}
