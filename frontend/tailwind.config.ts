import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./components/**/*.{js,ts,jsx,tsx,mdx}",
    "./app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        teal: {
          DEFAULT: "#0F6E56",
          light: "#E1F5EE",
          dark: "#085041",
          50: "#f0fdf8",
          100: "#dcfcef",
          200: "#bcf7e0",
          600: "#17a374",
          700: "#0F6E56",
          800: "#085041",
          900: "#054535",
        },
        amber: {
          DEFAULT: "#BA7517",
          light: "#FAEEDA",
          200: "#FAEEDA",
          700: "#BA7517",
        },
        cream: "#FAF8F3",
      },
      fontFamily: {
        sans: ["Plus Jakarta Sans", "ui-sans-serif", "system-ui", "sans-serif"],
        jakarta: ["Plus Jakarta Sans", "sans-serif"],
      },
      animation: {
        float: "float 3.5s ease-in-out infinite",
        "float-delayed": "float 3.5s ease-in-out 1s infinite",
        "float-delayed-2": "float 3.5s ease-in-out 2s infinite",
        "fade-in-up": "fadeInUp 0.6s ease-out forwards",
        "fade-in": "fadeIn 0.5s ease-out forwards",
      },
      keyframes: {
        float: {
          "0%, 100%": { transform: "translateY(0px)" },
          "50%": { transform: "translateY(-8px)" },
        },
        fadeInUp: {
          "0%": { opacity: "0", transform: "translateY(20px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
        fadeIn: {
          "0%": { opacity: "0" },
          "100%": { opacity: "1" },
        },
      },
      boxShadow: {
        "warm-sm": "0 2px 12px rgba(15, 110, 86, 0.06)",
        warm: "0 4px 24px rgba(15, 110, 86, 0.08)",
        "warm-md": "0 8px 40px rgba(15, 110, 86, 0.12)",
        "warm-lg": "0 16px 60px rgba(15, 110, 86, 0.16)",
      },
    },
  },
  plugins: [],
};

export default config;
