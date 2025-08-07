async function getWeather() {
  const city = document.getElementById("cityInput").value || "chicago";
  const res = await fetch(`/api/weather/${city}`);
  const data = await res.json();

  if (data.error) {
    document.getElementById("weatherResult").innerHTML = `<p>Error: ${data.error}</p>`;
    return;
  }

  const current = data.current;
  const location = data.location;
  const forecast = data.forecast.forecastday;

  let html = `<h2>${location.name}, ${location.country}</h2>`;
  html += `<p>Temperature: ${current.temp_c}°C (${current.temp_f}°F)</p>`;
  html += `<p>Condition: ${current.condition.text}</p>`;
  html += `<p>Air Quality Index: ${current.air_quality["us-epa-index"]}</p>`;

  html += `<h3>7-Day Forecast</h3><ul>`;
  forecast.forEach(day => {
    html += `<li>${day.date}: ${day.day.avgtemp_c}°C, ${day.day.condition.text}</li>`;
  });
  html += `</ul>`;

  document.getElementById("weatherResult").innerHTML = html;
}
