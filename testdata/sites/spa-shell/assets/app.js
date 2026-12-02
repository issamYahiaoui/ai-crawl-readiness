// Renders the page from the state embedded in the HTML, as a single-page app does.
(function () {
  var page = window.__INITIAL_STATE__.page;
  var root = document.getElementById("root");
  var article = document.createElement("article");
  var h1 = document.createElement("h1");
  h1.textContent = page.title;
  article.appendChild(h1);
  var intro = document.createElement("p");
  intro.textContent = page.body;
  article.appendChild(intro);
  page.sections.forEach(function (s) {
    var h2 = document.createElement("h2");
    h2.textContent = s.heading;
    var p = document.createElement("p");
    p.textContent = s.text;
    article.appendChild(h2);
    article.appendChild(p);
  });
  root.appendChild(article);
})();
