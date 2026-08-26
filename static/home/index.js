let query = new URLSearchParams(window.location.search)

let paginations = document.querySelectorAll(".pagination a")
paginations[0].style.backgroundColor = "rgba(53, 42, 42, 0.3)"

for (let i = 0; i < paginations.length; i++) {

    if (query.get("id") === paginations[i].id) {
        paginations[0].style.backgroundColor = " rgba(255, 255, 255, 0.027)"
        paginations[i].style.backgroundColor = "rgba(53, 42, 42, 0.3)"
    }

}


document.querySelector("#search").addEventListener("click", () => {
    document.querySelector(".search-modal").style.display = "flex";
    document.querySelector("#cancel-search").focus()
    document.querySelector("#prevent").style.display = "block";
})



//  creating and sending search request for auto suggestion starts here
let searchInput = document.querySelector(".searching input")
let searchSuggestionsDiv = document.querySelector(".search-modal .search-results")

document.querySelector("#Cancel").addEventListener("click", () => {
    // event to cancle and clear search input
    document.querySelector("#cancel-search").value = "";

    while (searchSuggestionsDiv.hasChildNodes()) {
        searchSuggestionsDiv.firstChild.remove()
    }

    document.querySelector(".search-modal").style.display = "none";
    document.querySelector("#prevent").style.display = "none";

})

let timeout

let Context

searchInput.addEventListener("input", () => {

    clearTimeout(timeout)

    if (Context) {
        Context.abort()
    }
    

    while (searchSuggestionsDiv.hasChildNodes()) {
        searchSuggestionsDiv.firstChild.remove()
    }

    timeout = setTimeout(() => {

         Context = new AbortController();

        fetch(`/search?lookFor=${searchInput.value}`, {

            signal: Context.signal

        }).then(res => res.json())
            .then(data => {

                for (let i = 0; i < data.length; i++) {
                    for (let j = 0; j < data[i].length; j++) {
                        let suggested = document.createElement("a")
                        suggested.innerText = `${data[i][j].FoundResult}   --${data[i][j].Source}`
                        suggested.href = "/more?id=" + data[i][j].Id

                        searchSuggestionsDiv.appendChild(suggested)
                        // console.log(suggested)
                        // console.log(i)
                    }
                }
                // console.log(data.members)
            })

    }, 400)
})



//  handling filter modal and sending the request starts here 

document.querySelector(".filterButton").addEventListener("click", () => {
    document.querySelector(".filter-modal").style.display = "flex";
    document.querySelector("#prevent").style.display = "block";
})



document.querySelector(".cancelFilter").addEventListener("click", () => {

    document.querySelector(".filter-modal form").reset()
    document.querySelector(".filter-modal").style.display = "none";
    document.querySelector("#prevent").style.display = "none";

})


let allFilterHeading = document.querySelectorAll(".upper .heading");

let allFilterMainDiv = document.querySelectorAll(".upper .mainDiv");

let allFilterEmoji = document.querySelectorAll(".emoji")

for (let i = 0; i < allFilterHeading.length; i++) {
    allFilterHeading[i].addEventListener("click", () => {

        if (allFilterMainDiv[i].style.display == "flex") {
            allFilterMainDiv[i].style.display = "none"
            allFilterEmoji[i].innerText = "➡"
        } else {
            allFilterMainDiv[i].style.display = "flex"
            allFilterEmoji[i].innerText = "⬇"
        }

    })
}

// blocking between minimum and maximum value starts here

let allMinimum = document.querySelectorAll(".min");
let allMaximum = document.querySelectorAll(".max");
let allExactCheck = document.querySelectorAll(".exactCheck")



// blocking between exact value and range starts here 

for (let i = 0; i < allMinimum.length; i++) {

    allMinimum[i].addEventListener("click", () => {


        if (allExactCheck[i].classList.contains("checkBoxDiv")) {
            let allCheckboxes = document.querySelectorAll(".checkBoxDiv input")

            for (let i = 0; i < allCheckboxes.length; i++) {
                allCheckboxes[i].checked = false
            }

        } else if (allExactCheck[i].min === "1957") {
            allExactCheck[i].value = "1957"
            document.querySelector("#rangeValue").innerText = "0"
        } else {
            allExactCheck[i].value = ""
        }

    })

    allMaximum[i].addEventListener("click", () => {


        if (allExactCheck[i].classList.contains("checkBoxDiv")) {
            let allCheckboxes = document.querySelectorAll(".checkBoxDiv input")

            for (let i = 0; i < allCheckboxes.length; i++) {
                allCheckboxes[i].checked = false
            }

        } else if (allExactCheck[i].min === "1957") {
            allExactCheck[i].value = "1957"
            document.querySelector("#rangeValue").innerText = "0"
        } else {
            allExactCheck[i].value = ""
        }

    })

}

for (let i = 0; i < allExactCheck.length; i++) {

    allExactCheck[i].addEventListener("click", () => {

        allMinimum[i].value = ""
        allMaximum[i].value = ""

    })
}

// blocking between exact value and range ends here 


for (let i = 0; i < allMinimum.length; i++) {
    allMinimum[i].addEventListener("input", () => {
        allMaximum[i].setAttribute("min", allMinimum[i].value)
    })
}
// blocking between minimum and maximum value starts here

// displaying range value starts here

document.querySelector(".rangeSlide").addEventListener("input", (e) => {
    if (e.currentTarget.value === "1957") {
        document.querySelector("#rangeValue").innerText = "0"
    } else {
        document.querySelector("#rangeValue").innerText = e.currentTarget.value;
    }

});

// displaying range value ends here


//  handling filter modal and sending the request ends here 



//  handling map modal and sending the request starts here 

document.querySelector(".mapButton").addEventListener("click", () => {
    document.querySelector(".map-modal").style.display = "flex";
    document.querySelector("#prevent").style.display = "block";
})


document.querySelector(".close-map").addEventListener("click", () => {
    document.getElementById("mapQuery").value = ""
    let mapModal = document.querySelector(".map-modal");

    if (mapModal.lastElementChild.tagName === "H3") {
        mapModal.lastElementChild.remove();
    }
    document.querySelector(".map-modal").style.display = "none";
    document.querySelector("#prevent").style.display = "none";
})

// Create the map once
var map = L.map("map").setView([0, 0], 2);

// Add OpenStreetMap tiles
L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
    attribution: '&copy; Loba Loba Squad'
}).addTo(map);

// Create a layer group to hold all markers
var markerGroup = L.layerGroup().addTo(map);


document.querySelector(".mapBtn").addEventListener("click", function () {

    let mapModal = document.querySelector(".map-modal");

    if (mapModal.lastElementChild.tagName === "H3") {
        mapModal.lastElementChild.remove();
    }

    var val = document.getElementById("mapQuery").value.trim();

    if (val === "") {
        return
    }


    fetch("/map", {
        method: "POST",
        headers: {
            "Content-Type": "text/plain"
        },
        body: val
    })
        .then(res => {
            if (!res.ok) {

                let h3Element = document.createElement("h3")

                if (res.status === 429) {
                    h3Element.innerText = "429 \n Too many request for now";
                    document.querySelector(".map-modal").appendChild(h3Element);
                    return
                }

                if (res.status === 404) {
                    h3Element.innerText = "404 \n Artist not found";
                    document.querySelector(".map-modal").appendChild(h3Element);
                    return
                }
            }

            return res.json();
        })
        .then(data => {
            // Remove old markers
            markerGroup.clearLayers();

            var markers = [];
            const polygonPoints = [];

            data.forEach(result => {

                // Skip if no places were returned
                if (!result.places || result.places.length === 0) {
                    return;
                }

                const place = result.places[0];

                console.log(place.formattedAddress);
                console.log(place.location.latitude);
                console.log(place.location.longitude);

                const marker = L.marker([
                    place.location.latitude,
                    place.location.longitude
                ])
                    .addTo(markerGroup)
                    .bindPopup(`
                <div>
                    <h4>${place.formattedAddress}</h4>
                   <a href="${place.googleMapsUri}"> <button id="detailsBtn">Get Direction</button> </a>
                </div>
            `);
                markers.push(marker);
                polygonPoints.push([
                    place.location.latitude,
                    place.location.longitude
                ]);
            });

            L.polygon(polygonPoints, {
                color: "red",
                fillColor: "blue",
                fillOpacity: 0.3
            }).addTo(map);
            // Zoom to show all markers
            // if (markers.length > 0) {
            const group = L.featureGroup(markers);

            map.fitBounds(group.getBounds(), {
                padding: [50, 50]
            });
            document.getElementById("map").style.display = "block"
            // } else {
            //     alert("No places found.");
            // }
        })
        .catch(err => {
            document.getElementById("map").style.display = "none"
        });
});