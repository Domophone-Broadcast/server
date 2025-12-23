package instant_buttons

import (
    "strings"
	"net/http"
	"gorm.io/gorm"
	"io"
)

var html = `<head>
  <link rel="stylesheet" href="/instant_buttons/style.css">
  <script src="/instant_buttons/script.js"></script>
</head>
<body onload="onload();">
    <center style="color:white;">Avaliable chimes</center>
    <template id="instant_template">
      <div class="instant">
        <div class="circle small-button-background" ></div>
        <button class="small-button" title="Jouer le son de " type="button"></button>
        <div class="small-button-shadow"></div>
        <a href="" class="instant-link link-secondary"></a>
      </div>
    </template>
    <div class="instants"></div>
</body>`

var js = `const colors=['#FF0000', '#FFFFFF', '#00FFFF', '#C0C0C0', '#0000FF', '#808080', '#0000A0', '#000000', '#ADD8E6', '#FFA500', '#800080', '#A52A2A', "#FFFF00", "#800000", "#00FF00", "#008000", "#FF00FF", "#808000" ]

function getRandomInt(max) {
  return Math.floor(Math.random() * max);
}

function new_btn(name){
    const instants_elem=document.getElementsByClassName('instants')[0];
    const instant_template = document.getElementById('instant_template');
    const cloned_template = instant_template.content.cloneNode(true);
    cloned_template.children[0].children[0].style.backgroundColor=colors[getRandomInt(colors.length)];
    cloned_template.children[0].children[1].setAttribute('title',"Jouer "+name+" sur les HP");
    cloned_template.children[0].children[1].onclick=()=>{
        fetch("/play?file="+name);
    }
    cloned_template.children[0].children[3].innerText=name;
    instants_elem.appendChild(cloned_template);
}

async function onload(){
    const reponse = await fetch("/chime");
    const chimes= await reponse.json();
    for(let i=0; i<chimes.length; i++){
        new_btn(chimes[i].name);
    }
}`

var css = `:root {
  --transparent_button_small_sprite:url("https://www.myinstants.com/media/images/transparent_button_small_sprite.png");
  --transparent_button_small_shadow:url("https://www.myinstants.com/media/images/transparent_button_small_shadow.png");
}

body{
    font-family: system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', 'Liberation Sans', sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Segoe UI Symbol', 'Noto Color Emoji';
    background-color: rgb(21, 32, 43);
}

.instants {
    margin: 30px 0;
    display: flex;
    flex-wrap: wrap;
    gap: 30px 10px;
    justify-content: center;
}

.instant {
    position:relative;
    vertical-align:top;
    width: 94px;
    text-align: center;
    word-wrap: break-word;
}

.small-button {
    width: 94px;
    height: 89px;
    position: absolute;
    background: var(--transparent_button_small_sprite) no-repeat;
    background-position: -5px -5px;
    border: 0;
    display: block;
    -webkit-tap-highlight-color: transparent;
}

.small-button:focus {
    background: var(--transparent_button_small_sprite) no-repeat;
    background-position: -5px -5px;
}

.small-button:active {
    background: var(--transparent_button_small_sprite) no-repeat;
    background-position: -109px -5px;
}

.small-button-background {
    width: 86px;
    height: 84px;
    margin-top: 3px;
    margin-left: 3px;
    position: absolute;
}

.small-button-shadow {
    width: 94px;
    height: 89px;
    margin-bottom:5px;
    background: var(--transparent_button_small_shadow) no-repeat;
}

.circle {
	border-radius: 50%;
}

.instant-link {
    font-size: 14px;
    text-decoration: underline; 
    display: block;
    line-height: 1.4em;
    height: 2.8em;
    overflow: hidden;
}

.link-secondary {
    color: #eeeeee;
}


.link-secondary:focus, .link-secondary:hover{
    color: #4e4e4e;
}`

func GetHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file_name :=strings.Join(strings.Split(r.URL.Path, "/")[2:], "/")
		if file_name=="buttons.html"{
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, html)
		}else if file_name=="script.js"{
			w.Header().Set("Content-Type", "application/javascript")
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, js)
		}else if file_name=="style.css"{
			w.Header().Set("Content-Type", "text/css")
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, css)
		}
	}
}