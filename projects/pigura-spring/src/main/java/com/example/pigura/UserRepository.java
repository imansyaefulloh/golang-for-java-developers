package com.example.pigura;

import java.util.Optional;
import org.springframework.data.jpa.repository.JpaRepository;

// region jpa
interface UserRepository extends JpaRepository<UserEntity, Long> {
    Optional<UserEntity> findByEmail(String email);
}
// endregion
