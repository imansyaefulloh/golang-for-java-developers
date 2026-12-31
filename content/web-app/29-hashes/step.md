---
title: Hashes and salts
slug: hashes
section: passwords
summary: See why a stolen database must not contain passwords, and why SHA-256 isn't enough.
---

## What you build

Nothing in Pigura changes yet. You run two programs that store passwords in a bad way and in a better way, and then steal one.

## Build it

### Why not store the password?

Databases get stolen, for example through an old backup. Many people use one password for several sites. With the passwords, a thief could also open their email.

The app doesn't need to know a password. It only has to recognize it.

### Hashes

A **hash function** turns a text into a number of fixed size. The same text always gives the same hash, and nobody can calculate the way back. SHA-256 is such a function.

Look at the first part of the output. `dewi` and `budi` have the same password, so they have the same hash. A thief sees that at once.

And a thief can guess. The program needs two attempts for `sunshine`. Lists with millions of common passwords exist, and a graphics card tries billions of SHA-256 hashes in a second. SHA-256 is made to be fast, and that's wrong for passwords.

### Slow, and with a salt

The second part does two things better:

- **A salt** is a random text for each user, and becomes part of the hash. It isn't secret. Equal passwords now have different hashes, so a thief must guess for each user alone.
- **Work.** The function PBKDF2 repeats the hash 200,000 times here. A single sign-in doesn't notice that. Billions of guesses do.

The programs have fixed salts, so that both languages print the same. A real salt is random.

Both languages have PBKDF2 in the standard library. The next chapter uses bcrypt, which also creates the salt and stores it with the hash.

### Hashing isn't encryption

What is encrypted can be decrypted with the key, and a thief may have the key too. A hash has no key and no way back. That's why an honest site can't send you your old password. It can only let you choose a new one.

## Try it

1. Give `budi` the salt of `dewi`. Now their hashes are equal again.
2. Change the 200,000 to 2,000,000, and compare the time.
3. Change one letter of a password. Is any part of the hash still the same?

Read more: [OWASP on storing passwords](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html).
