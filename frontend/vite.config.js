import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import {closeSync, openSync} from 'node:fs'
import {resolve} from 'node:path'

// main.go embeds frontend/dist, so Go code only compiles when that directory
// exists. A tracked, empty .gitkeep keeps a fresh clone buildable and
// testable (go vet / go test) before the frontend has been built; Vite
// empties the output directory on every build, so put the file back.
const keepDistPlaceholder = () => ({
  name: 'keep-dist-placeholder',
  closeBundle() {
    closeSync(openSync(resolve(__dirname, 'dist/.gitkeep'), 'a'))
  },
})

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue(), keepDistPlaceholder()]
})
