package style

// darkAdvice lists the two dark variant forms of the subset.
const darkAdvice = "write @custom-variant dark (&:where(.dark, .dark *)); or @custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *)); or leave it out to follow prefers-color-scheme"
