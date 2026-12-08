package com.figure8.figure8finds;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.scheduling.annotation.EnableScheduling;

@SpringBootApplication
@EnableScheduling
public class Figure8findsApplication {

	public static void main(String[] args) {
		SpringApplication.run(Figure8findsApplication.class, args);
	}

}
