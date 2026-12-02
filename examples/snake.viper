setup(12, 8);

let running = true;
let message = "Collect apples and avoid collisions!";

while (running) {
    render();

    print("          [W]          ");
    print("      [A] [S] [D]      ");
    print("");
    print("  WASD - Steer");
    print("  Q    - Quit");
    print("");
    print(message);
    print("Enter your move:");

    let key = input();
    let valid = false;

    if (key == nil or key == "q") {
        print("Thanks for playing VIPER!");
        print("Final score: " + str(score()));
        running = false;
    } else {
        if (key == "w") {
            turn("up");
            valid = true;
        }

        if (key == "a") {
            turn("left");
            valid = true;
        }

        if (key == "s") {
            turn("down");
            valid = true;
        }

        if (key == "d") {
            turn("right");
            valid = true;
        }

        if (valid) {
            move();
            message = "Collect apples and avoid collisions!";

            if (is_over()) {
                render();

                print("==========================");
                print("       GAME OVER!");
                print("  Final score: " + str(score()));
                print("==========================");
                print("Thanks for playing VIPER!");

                running = false;
            }
        } else {
            message = "Invalid input! Use WASD only.";
        }
    }
}