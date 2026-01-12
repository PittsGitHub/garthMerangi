cat > tailwind.config.js << "EOF";
module.exports = {
  content: ["./templates/**/*.gohtml"],
  theme: { extend: {} },
  plugins: [],
};
EOF;
