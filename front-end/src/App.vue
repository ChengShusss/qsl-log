<script setup lang="ts">
import { RouterView } from 'vue-router'
import Sidebar from './components/Sidebar.vue'

</script>

<template>
  <div id="app">
    <Sidebar />

    <header>
      <!-- <div style="display: flex; align-items: center;"> -->
      <div style="align-items: center;">
        <img alt="QSL logo" class="logo" src="@/assets/logo.svg" width="100" height="100" />
      </div>

      <div style="text-align: center;">
        <h1 style="margin: 0;">QSL Log</h1>
      </div>

    </header>

    <main style="padding: 2rem;">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
/* Global container for desktop layout */
div {
  max-width: 1400px; /* Restore reasonable desktop width */
  margin: 0 auto;
  padding: 0 2rem; /* Add more padding on sides for desktop */
  width: 100%;
}

/* Apply background to all pages */
#app {
  min-height: 100vh;
  background: linear-gradient(135deg, #e8f0fe 0%, #f3e8ff 100%); /* Desaturated blue-purple gradient */
}

/* Header styles */
header {
  line-height: 1.5;
  max-height: 100vh;
  /* display: grid; */
  /* grid-template-columns: auto 1fr auto; */
  align-items: center;
  padding: 1rem;
  background: rgba(245, 245, 245, 0.5); /* Semi-transparent background */
  backdrop-filter: blur(20px); /* Glassmorphism effect */
  -webkit-backdrop-filter: blur(20px); /* For Safari */
  margin-bottom: 2rem;
  border-bottom: 1px solid rgba(238, 238, 238, 0.8);
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05); /* Subtle shadow */
  border-radius: 15px;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

nav {
  width: 100%;
  font-size: 12px;
  text-align: center;
  margin-top: 2rem;
}

nav a.router-link-exact-active {
  color: var(--color-text);
}

nav a.router-link-exact-active:hover {
  background-color: transparent;
}

nav a {
  display: inline-block;
  padding: 0 1rem;
  border-left: 1px solid var(--color-border);
}

nav a:first-of-type {
  border: 0;
}

/* Main content styles */
main {
  padding: 2rem 0;
  /*  margin-left: 100px; /* Add margin to the left to avoid overlapping with collapsed sidebar */
  width: 100%; /* Adjust width to fit */
  transition: margin-left 0.3s ease, width 0.3s ease;
}

/* When sidebar is expanded on desktop */
@media (min-width: 1024px) {
  main.expanded {
    margin-left: 380px; /* Add more margin when sidebar is expanded */
    width: 100%; /* Adjust width to fit */
  }
}

@media (min-width: 1024px) {

  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }

  nav {
    text-align: left;
    margin-left: -1rem;
    font-size: 1rem;

    padding: 1rem 0;
    margin-top: 1rem;
  }
}
</style>
