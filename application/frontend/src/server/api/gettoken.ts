import { defineEventHandler, setCookie } from 'h3'

const envData = useRuntimeConfig();

export default defineEventHandler(async event => {
  
  const body = await readBody(event)
  
  const externalApiUrl = envData.urlBe + '/auth/pasetologinv2'

  try {
    // Mengambil data dari sumber eksternal
    const response = await fetch(externalApiUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'TOKEN-X-APP': 'fe7eafab6ca8f2eaea878550ed6331aa',
      },
      body: JSON.stringify(body.data),
    })

    const data = await response.json()

    const tokens = response.headers.get('TOKEN-X-ACCESS')||""

    const wAccess = tokens.slice(0, 5) + 'W' + tokens.slice(5);

    setCookie(event, 'w-access', wAccess, {
      httpOnly: true,
      sameSite: 'strict',
      maxAge: 60 * 60 * 24, // 1 hari
    });

    // Mengembalikan data ke klien
    return {
      data
      //,token: response.headers.get('TOKEN-X-ACCESS'),
    }
  }
  catch (err: any) {
    
    return {
      success: false,
      message: err.message || 'Unknown error occurred',
    }
  }
})
