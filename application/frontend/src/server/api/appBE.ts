import { defineEventHandler, getCookie } from 'h3';

const envData = useRuntimeConfig();

export default defineEventHandler(async event => {
  const tokens = getCookie(event, 'w-access')||"";

  const wAccess = tokens.slice(0, 5) + tokens.slice(5 + 1);

  const body = await readBody(event)

  // URL dari sumber data eksternal
  const externalApiUrl = `${envData.urlBe}/${body.params}`

  try {
    // Mengambil data dari sumber eksternal
    if (body.aksi === 'POST') {
      const response = await fetch(externalApiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${wAccess}`,
        },
        body: JSON.stringify(body.data),
      })

      const data = await response.json()

      // Mengembalikan data ke klien
      return {
        data,
      }
    }
    else if (body.aksi === 'DELETE') {
      const response = await fetch(externalApiUrl, {
        method: 'DELETE',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${wAccess}`,
        },
      })

      const data = await response.json()

      // Mengembalikan data ke klien
      return {
        data,
      }
    }
    else if (body.aksi === 'PUT') {
      console.log("URL: ", externalApiUrl)
      console.log("DATA: ", JSON.stringify(body.data))
      const response = await fetch(externalApiUrl, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${wAccess}`,
        },
        body: JSON.stringify(body.data),
      })

      const data = await response.json()

      // Mengembalikan data ke klien
      console.log("Res: ", data)
      return {
        data,
      }
    }
    else {
      const response = await fetch(externalApiUrl, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${wAccess}`,
        },
      })

      const data = await response.json()
      
      // Mengembalikan data ke klien
      return {
        data,
      }
    }
  }
  catch (err: any) {
    // Menangani error
    console.error('Error:', err)

    return {
      success: false,
      message: err.message || 'Unknown error occurred',
    }
  }
})
