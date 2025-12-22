const colors=['#FF0000', '#FFFFFF', '#00FFFF', '#C0C0C0', '#0000FF', '#808080', '#0000A0', '#000000', '#ADD8E6', '#FFA500', '#800080', '#A52A2A', "#FFFF00", "#800000", "#00FF00", "#008000", "#FF00FF", "#808000" ]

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
}