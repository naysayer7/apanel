import { ref } from 'vue'

export const primarySections = ['processes', 'files', 'network', 'docker']

// All other sections occupy the More position in the bottom bar.
export function sectionIndex(path: string) {
  const index = primarySections.indexOf(path.split('/')[1] ?? '')
  return index < 0 ? primarySections.length : index
}

const query = window.matchMedia('(max-width: 700px)')
export const mobile = ref(query.matches)
query.addEventListener('change', (event) => (mobile.value = event.matches))
