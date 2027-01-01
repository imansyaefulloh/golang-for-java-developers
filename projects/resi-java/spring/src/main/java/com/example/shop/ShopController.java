package com.example.shop;

import java.time.Clock;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestParam;

// region controller
@Controller
public class ShopController {
    private final ShipmentStore store;
    private final Courier courier;
    private final Clock clock;

    ShopController(ShipmentStore store, Courier courier, Clock clock) {
        this.store = store;
        this.courier = courier;
        this.clock = clock;
    }

    @GetMapping("/")
    String home(Model model) {
        model.addAttribute("shipments", store.all());
        return "home";
    }
    // endregion

    @GetMapping("/late")
    String late(Model model) {
        var now = clock.instant();
        model.addAttribute("shipments", store.all().stream().filter(p -> p.late(now)).toList());
        return "home";
    }

    @PostMapping("/parcels")
    String create(@RequestParam String name) {
        var number = courier.create(name);
        store.add(new Shipment(number, name, "announced", clock.instant()));
        return "redirect:/";
    }
}
