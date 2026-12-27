---
title: "Embedding instead of inheritance"
slug: embedding
section: modeling
summary: Build a coffee machine on top of a device, without a superclass.
---

## The task

A coffee machine is a device that also counts cups. Use it a few times, and print its name and status.

## How Go does it

Go has no `extends`. To reuse a type, you put it inside another one. If you leave out the field name, the type is **embedded**:

```go
type CoffeeMachine struct {
	Device
	cups int
}
```

Fields and methods of `Device` can now be used as if they belonged to `CoffeeMachine`. That's why `machine.Use(3)` and `machine.Name` work. Without embedding, you would write `machine.device.Use(3)`.

This looks like inheritance, but it is only a shorter way to write. The machine *has* a `Device`, and `machine.Use(3)` means `machine.Device.Use(3)`.

`CoffeeMachine` declares a `Status` of its own, which hides the embedded one. With `m.Device.Status()`, it still reaches the original, like `super.status()` in Java. The field's name is the name of the type.

Embedding helps with interfaces. If an interface asks for `Use`, a `*CoffeeMachine` fits, because the embedded method counts.

You can embed several types. If two of them have a method with the same name, you must say which one you mean. You can also embed an interface in another one to combine their methods.

There are no abstract classes and no `protected`. For behavior that differs between types, Go code uses an interface, as in lesson 12.

Java developers often hear "prefer composition over inheritance". Go leaves you only composition, and makes it short.

## Watch out for

- **A `CoffeeMachine` is not a `Device`.** A function with a parameter of type `*Device` refuses `&machine`. Pass `&machine.Device`, or let the function ask for an interface.
- **Embedded methods never call your new version.** If a method of `Device` calls `d.Status()`, it always gets the one of `Device`. In Java, it would get the overridden one.
- **Everything becomes visible.** Embedding also offers methods that you may not want to have on the outer type. If you only want to use a type, give the field a name.

## Try this

1. Add this method, and call `machine.Report()`. Where are the cups? Add the same to `Device` in Java, and compare.

   ```go
   func (d *Device) Report() {
   	fmt.Println(d.Status())
   }
   ```

2. Remove the `Status` method of `CoffeeMachine`. The program still works, with the embedded one.
3. Write `var d *Device = &machine` and read the error.

Read more: [embedding in "Effective Go"](https://go.dev/doc/effective_go#embedding) and [inheritance in the Go FAQ](https://go.dev/doc/faq#inheritance).
