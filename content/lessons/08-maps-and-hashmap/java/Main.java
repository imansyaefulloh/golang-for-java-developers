import java.util.HashMap;
import java.util.List;
import java.util.TreeMap;

public class Main {
    public static void main(String[] args) {
        var answers = List.of(
                "mango", "vanilla", "mango",
                "coconut", "vanilla", "mango");

        var votes = new HashMap<String, Integer>();
        for (String flavor : answers) {
            votes.merge(flavor, 1, Integer::sum);
        }

        new TreeMap<>(votes).forEach((flavor, count) ->
                System.out.println(flavor + " " + count));

        if (!votes.containsKey("durian")) {
            System.out.println("nobody chose durian");
        }

        votes.remove("coconut");
        System.out.println("Flavors left: " + votes.size());
    }
}
