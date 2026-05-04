const API = '/v1';

// Load the today card automatically when the page opens.
window.addEventListener('load', loadTodayCard);

// loadTodayCard fetches the today endpoint and populates the top status card.
async function loadTodayCard() {
  const card = document.getElementById('today-card');
  try {
    const res  = await fetch(`${API}/holidays/today`);
    const data = await res.json();

    if (data.is_holiday) {
      card.className = 'today-card holiday';
      card.innerHTML = `
        <div class="label">Today - ${data.date}</div>
        <div class="occasion">${data.occasion}</div>
        <div class="message">${data.message}</div>
      `;
    } else {
      card.className = 'today-card not-holiday';
      card.innerHTML = `
        <div class="label">Today - ${data.date}</div>
        <div class="occasion" style="color:#f38ba8">Not a Holiday</div>
        <div class="message">${data.message}</div>
      `;
    }
  } catch (err) {
    card.innerHTML = `<p class="loading">Could not reach the server.</p>`;
  }
}

// load fetches the selected endpoint and renders the results panel.
async function load(type) {
  // Highlight the active button.
  document.querySelectorAll('.btn').forEach(b => b.classList.remove('active'));
  event.target.classList.add('active');

  const results = document.getElementById('results');
  results.innerHTML = `<p class="loading">Loading...</p>`;

  try {
    let res, data, html;

    switch (type) {

      // All holidays for 2026.
      case 'all':
        res  = await fetch(`${API}/holidays/year/2026`);
        data = await res.json();
        html = renderTitle(`All Holidays - ${data.year}`);
        html += renderHolidayList(data.holidays);
        break;

      // Holidays in the current month.
      case 'current-month':
        res  = await fetch(`${API}/holidays/current-month`);
        data = await res.json();
        html = renderTitle(`Holidays in ${data.month}`);
        html += renderHolidayList(data.holidays);
        break;

      // Holidays in next month.
      case 'next-month':
        res  = await fetch(`${API}/holidays/next-month`);
        data = await res.json();
        html = renderTitle(`Holidays in ${data.month}`);
        html += renderHolidayList(data.holidays);
        break;

      // The next upcoming holiday.
      case 'next':
        res  = await fetch(`${API}/holidays/next`);
        data = await res.json();
        if (data.message) {
          html = renderTitle('Next Holiday') + `<p class="no-results">${data.message}</p>`;
        } else {
          html = renderTitle('Next Holiday');
          html += renderHolidayList([data.next_holiday]);
        }
        break;

      // All occasion names.
      case 'occasions':
        res  = await fetch(`${API}/holidays/occasions`);
        data = await res.json();
        html = renderTitle('All Occasions');
        html += renderSimpleList(data.occasions);
        break;

      // All date strings.
      case 'dates':
        res  = await fetch(`${API}/holidays/dates`);
        data = await res.json();
        html = renderTitle('All Dates');
        html += renderSimpleList(data.dates);
        break;

      // All day names.
      case 'days':
        res  = await fetch(`${API}/holidays/days`);
        data = await res.json();
        html = renderTitle('All Days');
        html += renderSimpleList(data.days);
        break;

      default:
        html = `<p class="no-results">Unknown option.</p>`;
    }

    results.innerHTML = html;

  } catch (err) {
    results.innerHTML = `<p class="no-results">Could not reach the server. Is it running?</p>`;
  }
}

// renderTitle returns the HTML for a results section heading.
function renderTitle(title) {
  return `<div class="results-title">${title}</div>`;
}

// renderHolidayList returns the HTML for a list of holiday cards.
function renderHolidayList(holidays) {
  if (!holidays || holidays.length === 0) {
    return `<p class="no-results">No holidays found.</p>`;
  }
  return holidays.map(h => `
    <div class="holiday-card">
      <div class="holiday-occasion">${h.occasion}</div>
      <div class="holiday-meta">${h.day}<br>${h.date}</div>
    </div>
  `).join('');
}

// renderSimpleList returns the HTML for a plain list of strings.
function renderSimpleList(items) {
  if (!items || items.length === 0) {
    return `<p class="no-results">No items found.</p>`;
  }
  return items.map(item => `<div class="list-item">${item}</div>`).join('');
}