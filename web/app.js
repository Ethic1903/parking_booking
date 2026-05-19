const app = document.getElementById("app");

const state = {
  token: localStorage.getItem("token") || "",
  status: "Ready.",
  me: null,
  users: [],
  lots: [],
  spots: [],
  bookings: [],
};

let socket = null;

const roleLabels = ["admin", "operator", "driver"];
const spotStatuses = ["available", "reserved", "occupied", "out_of_service"];

const setStatus = (text) => {
  state.status = text;
  render();
};

const isAdmin = (role) => role === "admin";
const isManager = (role) => role === "admin" || role === "operator";

const formatDate = (value) => {
  if (!value) return "-";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
};

const request = async (path, options = {}) => {
  const headers = new Headers(options.headers || {});
  headers.set("Content-Type", "application/json");
  if (state.token) {
    headers.set("Authorization", `Bearer ${state.token}`);
  }

  const response = await fetch(path, {
    ...options,
    headers,
  });

  if (response.status === 204) {
    return null;
  }

  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(payload.error || `Request failed: ${response.status}`);
  }

  return payload;
};

const api = {
  login: (username, password) =>
    request("/api/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    }),
  me: () => request("/api/me"),
  listUsers: () => request("/api/users"),
  createUser: (payload) =>
    request("/api/users", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateUserRole: (id, role) =>
    request(`/api/users/${id}`, {
      method: "PUT",
      body: JSON.stringify({ role }),
    }),
  deleteUser: (id) =>
    request(`/api/users/${id}`, {
      method: "DELETE",
    }),
  listLots: () => request("/api/lots"),
  createLot: (payload) =>
    request("/api/lots", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateLot: (id, payload) =>
    request(`/api/lots/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  deleteLot: (id) =>
    request(`/api/lots/${id}`, {
      method: "DELETE",
    }),
  listSpots: () => request("/api/spots"),
  createSpot: (payload) =>
    request("/api/spots", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  updateSpot: (id, payload) =>
    request(`/api/spots/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),
  deleteSpot: (id) =>
    request(`/api/spots/${id}`, {
      method: "DELETE",
    }),
  listBookings: () => request("/api/bookings"),
  createBooking: (payload) =>
    request("/api/bookings", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  cancelBooking: (id) =>
    request(`/api/bookings/${id}`, {
      method: "DELETE",
    }),
};

const refresh = async () => {
  if (!state.token) return;
  try {
    const [me, lots, spots, bookings] = await Promise.all([
      api.me(),
      api.listLots(),
      api.listSpots(),
      api.listBookings(),
    ]);
    state.me = me;
    state.lots = lots;
    state.spots = spots;
    state.bookings = bookings;

    if (isAdmin(me?.role)) {
      state.users = await api.listUsers();
    } else {
      state.users = [];
    }

    setStatus("Data refreshed.");
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Refresh failed");
  }
};

const logout = () => {
  state.token = "";
  localStorage.removeItem("token");
  state.me = null;
  state.users = [];
  state.lots = [];
  state.spots = [];
  state.bookings = [];
  if (socket) {
    socket.close();
    socket = null;
  }
  setStatus("Logged out.");
};

const connectWebSocket = () => {
  if (!state.token) return;
  if (socket) {
    socket.close();
  }
  const protocol = window.location.protocol === "https:" ? "wss" : "ws";
  socket = new WebSocket(`${protocol}://${window.location.host}/ws/updates`);
  socket.onmessage = () => refresh();
  socket.onopen = () => setStatus("WebSocket connected.");
  socket.onclose = () => setStatus("WebSocket disconnected.");
};

const handleLogin = async (event) => {
  event.preventDefault();
  const form = new FormData(event.target);
  const username = String(form.get("username") || "");
  const password = String(form.get("password") || "");

  try {
    const payload = await api.login(username, password);
    state.token = payload.token;
    localStorage.setItem("token", payload.token);
    state.me = payload.user;
    setStatus(`Welcome, ${payload.user.username}.`);
    await refresh();
    connectWebSocket();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Login failed");
  }
};

const handleCreateUser = async (event) => {
  event.preventDefault();
  const form = new FormData(event.target);
  try {
    await api.createUser({
      username: String(form.get("username") || "").trim(),
      password: String(form.get("password") || ""),
      role: String(form.get("role") || "").trim(),
    });
    event.target.reset();
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Create user failed");
  }
};

const handleCreateLot = async (event) => {
  event.preventDefault();
  const form = new FormData(event.target);
  try {
    await api.createLot({
      name: String(form.get("name") || ""),
      address: String(form.get("address") || ""),
      city: String(form.get("city") || ""),
      capacity: Number(form.get("capacity") || 0),
    });
    event.target.reset();
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Create lot failed");
  }
};

const handleCreateSpot = async (event) => {
  event.preventDefault();
  const form = new FormData(event.target);
  try {
    await api.createSpot({
      lot_id: Number(form.get("lot_id") || 0),
      label: String(form.get("label") || ""),
      status: String(form.get("status") || "available"),
      level: String(form.get("level") || ""),
    });
    event.target.reset();
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Create spot failed");
  }
};

const handleCreateBooking = async (event) => {
  event.preventDefault();
  const form = new FormData(event.target);
  const start = String(form.get("start_time") || "");
  const end = String(form.get("end_time") || "");
  try {
    await api.createBooking({
      spot_id: Number(form.get("spot_id") || 0),
      vehicle_plate: String(form.get("vehicle_plate") || ""),
      start_time: start ? new Date(start).toISOString() : "",
      end_time: end ? new Date(end).toISOString() : "",
    });
    event.target.reset();
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Create booking failed");
  }
};

const handleEditLot = async (id) => {
  const lot = state.lots.find((item) => item.id === id);
  if (!lot) return;
  const name = window.prompt("Name", lot.name);
  if (name === null) return;
  const address = window.prompt("Address", lot.address);
  if (address === null) return;
  const city = window.prompt("City", lot.city);
  if (city === null) return;
  const capacityRaw = window.prompt("Capacity", String(lot.capacity));
  if (capacityRaw === null) return;

  try {
    await api.updateLot(id, {
      name: name.trim(),
      address: address.trim(),
      city: city.trim(),
      capacity: Number(capacityRaw || 0),
    });
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Update lot failed");
  }
};

const handleEditSpot = async (id) => {
  const spot = state.spots.find((item) => item.id === id);
  if (!spot) return;
  const lotIDRaw = window.prompt("Lot ID", String(spot.lot_id));
  if (lotIDRaw === null) return;
  const label = window.prompt("Label", spot.label);
  if (label === null) return;
  const status = window.prompt("Status", spot.status);
  if (status === null) return;
  const level = window.prompt("Level", spot.level);
  if (level === null) return;

  try {
    await api.updateSpot(id, {
      lot_id: Number(lotIDRaw || 0),
      label: label.trim(),
      status: status.trim(),
      level: level.trim(),
    });
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Update spot failed");
  }
};

const handleUpdateUserRole = async (id) => {
  const user = state.users.find((item) => item.id === id);
  if (!user) return;
  const role = window.prompt("Role", user.role);
  if (role === null) return;

  try {
    await api.updateUserRole(id, role.trim());
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Update role failed");
  }
};

const handleDeleteUser = async (id) => {
  if (!window.confirm("Delete this user?")) return;
  try {
    await api.deleteUser(id);
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Delete user failed");
  }
};

const handleDeleteLot = async (id) => {
  if (!window.confirm("Delete this lot?")) return;
  try {
    await api.deleteLot(id);
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Delete lot failed");
  }
};

const handleDeleteSpot = async (id) => {
  if (!window.confirm("Delete this spot?")) return;
  try {
    await api.deleteSpot(id);
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Delete spot failed");
  }
};

const handleCancelBooking = async (id) => {
  if (!window.confirm("Cancel this booking?")) return;
  try {
    await api.cancelBooking(id);
    await refresh();
  } catch (err) {
    setStatus(err instanceof Error ? err.message : "Cancel booking failed");
  }
};

const renderTable = (title, headers, rows) => {
  const headerCells = headers.map((label) => `<div>${label}</div>`).join("");
  const body = rows.length
    ? rows
        .map(
          (row) =>
            `<div class="row">${row.map((cell) => `<div>${cell}</div>`).join("")}</div>`
        )
        .join("")
    : `<div class="empty">No data yet</div>`;

  return `
    <div class="card">
      <h3>${title}</h3>
      <div class="table">
        <div class="row header">${headerCells}</div>
        ${body}
      </div>
    </div>
  `;
};

const render = () => {
  if (!app) return;

  if (!state.token) {
    app.innerHTML = `
      <div class="panel-header">
        <div>
          <h2>Sign in</h2>
          <p class="muted">Use seeded demo accounts.</p>
        </div>
      </div>
      <div class="status">${state.status}</div>
      <form class="form-grid" id="login-form">
        <label>
          Username
          <input name="username" placeholder="admin" />
        </label>
        <label>
          Password
          <input name="password" type="password" placeholder="admin123" />
        </label>
        <button type="submit">Login</button>
      </form>
      <p class="hint">admin/admin123, operator/operator123, driver/driver123</p>
    `;

    const form = document.getElementById("login-form");
    if (form) {
      form.addEventListener("submit", handleLogin);
    }
    return;
  }

  const canManage = isManager(state.me?.role);
  const canAdmin = isAdmin(state.me?.role);

  app.innerHTML = `
    <div class="panel-header">
      <div>
        <h2>Control center</h2>
        <p class="muted">Signed in as ${state.me?.username || ""} (${state.me?.role || ""}).</p>
      </div>
      <div class="panel-actions">
        <button class="ghost" data-action="refresh">Refresh</button>
        <button class="ghost" data-action="logout">Logout</button>
      </div>
    </div>
    <div class="status">${state.status}</div>

    ${canAdmin ? `
      <div class="card">
        <h3>Users</h3>
        <form class="form-grid" id="user-form">
          <label>
            Username
            <input name="username" placeholder="new-user" />
          </label>
          <label>
            Password
            <input name="password" type="password" placeholder="password" />
          </label>
          <label>
            Role
            <select name="role">
              ${roleLabels.map((role) => `<option value="${role}">${role}</option>`).join("")}
            </select>
          </label>
          <button type="submit">Create user</button>
        </form>
        <div class="table">
          <div class="row header">
            <div>ID</div>
            <div>Username</div>
            <div>Role</div>
            <div>Actions</div>
          </div>
          ${state.users.length ? state.users.map((user) => `
            <div class="row">
              <div>${user.id}</div>
              <div>${user.username}</div>
              <div>${user.role}</div>
              <div class="actions">
                <button class="ghost" data-action="user-role" data-id="${user.id}">Change role</button>
                <button class="ghost" data-action="user-delete" data-id="${user.id}">Delete</button>
              </div>
            </div>
          `).join("") : `<div class="empty">No users yet</div>`}
        </div>
      </div>
    ` : ""}

    <div class="columns">
      <div class="card">
        <h3>Parking lots</h3>
        ${canManage ? `
          <form class="form-grid" id="lot-form">
            <label>
              Name
              <input name="name" placeholder="Central Plaza" />
            </label>
            <label>
              Address
              <input name="address" placeholder="10 Main St" />
            </label>
            <label>
              City
              <input name="city" placeholder="Metroville" />
            </label>
            <label>
              Capacity
              <input name="capacity" type="number" min="1" value="50" />
            </label>
            <button type="submit">Create lot</button>
          </form>
        ` : ""}
        <div class="table">
          <div class="row header">
            <div>ID</div>
            <div>Name</div>
            <div>City</div>
            <div>Capacity</div>
            <div>Actions</div>
          </div>
          ${state.lots.length ? state.lots.map((lot) => `
            <div class="row">
              <div>${lot.id}</div>
              <div>${lot.name}</div>
              <div>${lot.city}</div>
              <div>${lot.capacity}</div>
              <div class="actions">
                ${canManage ? `<button class="ghost" data-action="lot-edit" data-id="${lot.id}">Edit</button>` : ""}
                ${canAdmin ? `<button class="ghost" data-action="lot-delete" data-id="${lot.id}">Delete</button>` : ""}
              </div>
            </div>
          `).join("") : `<div class="empty">No lots yet</div>`}
        </div>
      </div>

      <div class="card">
        <h3>Parking spots</h3>
        ${canManage ? `
          <form class="form-grid" id="spot-form">
            <label>
              Lot ID
              <input name="lot_id" type="number" min="1" placeholder="1" />
            </label>
            <label>
              Label
              <input name="label" placeholder="A-010" />
            </label>
            <label>
              Status
              <select name="status">
                ${spotStatuses.map((status) => `<option value="${status}">${status}</option>`).join("")}
              </select>
            </label>
            <label>
              Level
              <input name="level" placeholder="L1" />
            </label>
            <button type="submit">Create spot</button>
          </form>
        ` : ""}
        <div class="table">
          <div class="row header">
            <div>ID</div>
            <div>Lot</div>
            <div>Label</div>
            <div>Status</div>
            <div>Actions</div>
          </div>
          ${state.spots.length ? state.spots.map((spot) => `
            <div class="row">
              <div>${spot.id}</div>
              <div>${spot.lot_id}</div>
              <div>${spot.label}</div>
              <div>${spot.status}</div>
              <div class="actions">
                ${canManage ? `<button class="ghost" data-action="spot-edit" data-id="${spot.id}">Edit</button>` : ""}
                ${canAdmin ? `<button class="ghost" data-action="spot-delete" data-id="${spot.id}">Delete</button>` : ""}
              </div>
            </div>
          `).join("") : `<div class="empty">No spots yet</div>`}
        </div>
      </div>

      <div class="card">
        <h3>Bookings</h3>
        <form class="form-grid" id="booking-form">
          <label>
            Spot ID
            <input name="spot_id" type="number" min="1" placeholder="1" />
          </label>
          <label>
            Vehicle plate
            <input name="vehicle_plate" placeholder="A123BC" />
          </label>
          <label>
            Start time
            <input name="start_time" type="datetime-local" />
          </label>
          <label>
            End time
            <input name="end_time" type="datetime-local" />
          </label>
          <button type="submit">Create booking</button>
        </form>
        <div class="table">
          <div class="row header">
            <div>ID</div>
            <div>Spot</div>
            <div>Plate</div>
            <div>Status</div>
            <div>Start</div>
            <div>End</div>
            <div>Actions</div>
          </div>
          ${state.bookings.length ? state.bookings.map((booking) => `
            <div class="row">
              <div>${booking.id}</div>
              <div>${booking.spot_id}</div>
              <div>${booking.vehicle_plate}</div>
              <div>${booking.status}</div>
              <div>${formatDate(booking.start_time)}</div>
              <div>${formatDate(booking.end_time)}</div>
              <div class="actions">
                <button class="ghost" data-action="booking-cancel" data-id="${booking.id}">Cancel</button>
              </div>
            </div>
          `).join("") : `<div class="empty">No bookings yet</div>`}
        </div>
      </div>
    </div>
  `;

  const userForm = document.getElementById("user-form");
  if (userForm) {
    userForm.addEventListener("submit", handleCreateUser);
  }
  const lotForm = document.getElementById("lot-form");
  if (lotForm) {
    lotForm.addEventListener("submit", handleCreateLot);
  }
  const spotForm = document.getElementById("spot-form");
  if (spotForm) {
    spotForm.addEventListener("submit", handleCreateSpot);
  }
  const bookingForm = document.getElementById("booking-form");
  if (bookingForm) {
    bookingForm.addEventListener("submit", handleCreateBooking);
  }
};

if (app) {
  app.addEventListener("click", (event) => {
    const target = event.target.closest("[data-action]");
    if (!target) return;
    const action = target.dataset.action;
    const id = Number(target.dataset.id || 0);

    switch (action) {
      case "refresh":
        refresh();
        break;
      case "logout":
        logout();
        break;
      case "lot-edit":
        handleEditLot(id);
        break;
      case "lot-delete":
        handleDeleteLot(id);
        break;
      case "spot-edit":
        handleEditSpot(id);
        break;
      case "spot-delete":
        handleDeleteSpot(id);
        break;
      case "booking-cancel":
        handleCancelBooking(id);
        break;
      case "user-role":
        handleUpdateUserRole(id);
        break;
      case "user-delete":
        handleDeleteUser(id);
        break;
      default:
        break;
    }
  });
}

render();
if (state.token) {
  refresh();
  connectWebSocket();
}
