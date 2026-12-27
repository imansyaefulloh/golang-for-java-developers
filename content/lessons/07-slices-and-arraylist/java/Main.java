import java.util.ArrayList;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        var steps = new ArrayList<>(
                List.of(4200, 8100, 6500, 9000, 7300, 3900));
        steps.add(10200);
        steps.add(5600);

        int days = steps.size();
        var lastWeek = steps.subList(days - 7, days);

        int total = 0;
        for (int day : lastWeek) {
            total += day;
        }

        System.out.println("Days recorded: " + days);
        System.out.println("Last week: " + lastWeek);
        System.out.println("Average: " + total / 7);
    }
}
