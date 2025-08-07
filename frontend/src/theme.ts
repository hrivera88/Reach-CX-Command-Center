import { createTheme } from '@mui/material/styles';

const theme = createTheme({
  palette: {
    primary: {
      main: '#1e7cf8',
      light: '#65e2fc',
      dark: '#171776',
    },
    secondary: {
      main: '#59c1fe',
      light: '#a1fef3',
    },
    background: {
      default: '#e5eef7',
      paper: '#ffffff',
    },
    text: {
      primary: '#171776',
      secondary: '#6c757e',
    },
  },
  typography: {
    fontFamily: 'Lato, Arial, sans-serif',
    h1: {
      fontWeight: 700,
      fontSize: '2.5rem',
      color: '#171776',
    },
    h2: {
      fontWeight: 700,
      fontSize: '2rem',
      color: '#171776',
    },
    h3: {
      fontWeight: 400,
      fontSize: '1.5rem',
      color: '#171776',
    },
    h4: {
      fontWeight: 400,
      fontSize: '1.25rem',
      color: '#171776',
    },
    body1: {
      fontWeight: 400,
      fontSize: '1rem',
      color: '#6c757e',
    },
    body2: {
      fontWeight: 300,
      fontSize: '0.875rem',
      color: '#adb7c1',
    },
  },
  components: {
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          textTransform: 'none',
          fontWeight: 400,
        },
      },
    },
    MuiCard: {
      styleOverrides: {
        root: {
          borderRadius: 12,
          boxShadow: '0 2px 12px rgba(23, 23, 118, 0.1)',
        },
      },
    },
    MuiAppBar: {
      styleOverrides: {
        root: {
          backgroundColor: '#ffffff',
          color: '#171776',
          boxShadow: '0 2px 12px rgba(23, 23, 118, 0.1)',
        },
      },
    },
  },
});