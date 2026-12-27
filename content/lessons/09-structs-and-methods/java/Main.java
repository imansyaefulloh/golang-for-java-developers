import java.util.ArrayList;
import java.util.List;

class Account {
    private final String owner;
    private int balance;
    private final List<Integer> deposits = new ArrayList<>();

    Account(String owner) {
        this.owner = owner;
    }

    void deposit(int amount) {
        balance += amount;
        deposits.add(amount);
    }

    void printStatement() {
        System.out.println("Account of " + owner);
        for (int amount : deposits) {
            System.out.println("  deposit " + amount);
        }
        System.out.println("  balance " + balance);
    }
}

public class Main {
    public static void main(String[] args) {
        var account = new Account("Dewi");
        account.deposit(120);
        account.deposit(30);
        account.printStatement();
    }
}
