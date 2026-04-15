# ASCII - ART - WEB
## Description

ASCII Art Web is a Go-based web application that allows users to generate ASCII art from text through a graphical user interface (GUI).

Instead of using the command line like the previous ASCII project, this version provides a web page where users can:

Enter text
Select a banner style (standard, shadow, or thinkertoy)
Generate and view ASCII art directly in the browser

The application uses Go’s net/http package to handle HTTP requests and html/template to dynamically render results on the webpage.

## Usage: How to Run
1. Clone the repository
git clone <your-repo-link>
cd ascii-art-web
cd cmd
2. Run the server
go run .
3. Open in browser

Go to:

http://localhost:8080/

4. Use the app

Enter text in the input field

Select a banner style

Click the Generate button

View the generated ASCII art on the page