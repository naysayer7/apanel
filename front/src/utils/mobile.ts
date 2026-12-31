import { ref } from 'vue'

const query = window.matchMedia('(max-width: 700px)')
export const mobile = ref(query.matches)
query.addEventListener('change', (event) => (mobile.value = event.matches))
