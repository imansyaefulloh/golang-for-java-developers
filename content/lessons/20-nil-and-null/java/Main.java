import java.util.ArrayList;
import java.util.List;
import java.util.Map;

class Contact {
    final String name;
    final List<String> phones = new ArrayList<>();

    Contact(String name) {
        this.name = name;
    }
}

public class Main {
    /** Also works if there is no contact. */
    static String firstPhone(Contact contact) {
        if (contact == null || contact.phones.isEmpty()) {
            return "no number";
        }
        return contact.phones.getFirst();
    }

    public static void main(String[] args) {
        var dewi = new Contact("Dewi");
        var budi = new Contact("Budi");
        budi.phones.add("555-0101");

        var book = Map.of("Dewi", dewi, "Budi", budi);
        for (String name : List.of("Budi", "Dewi", "Rani")) {
            String phone = firstPhone(book.get(name));
            System.out.println(name + " has " + phone);
        }

        for (String phone : dewi.phones) {
            System.out.println("Never printed: " + phone);
        }
        System.out.println("Numbers: " + dewi.phones.size());

        Map<String, Contact> old = Map.of(); // not null
        System.out.println("In the old book: " + old.size());
    }
}
