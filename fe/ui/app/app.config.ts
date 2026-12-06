export default defineAppConfig({
  ui: {
    colors: {
      primary: 'teal',
      neutral: 'slate'
    },
    button: {
      defaultVariants: {
        size: 'md'
      }
    },
    card: {
      slots: {
        root: 'rounded-xl shadow-xs'
      }
    },
    input: {
      defaultVariants: {
        size: 'md'
      }
    },
    textarea: {
      defaultVariants: {
        size: 'md'
      }
    }
  }
})
