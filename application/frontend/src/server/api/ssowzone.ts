import { defineEventHandler } from 'h3';

const envData = useRuntimeConfig();

export default defineEventHandler(async (event) => {
  
  const body = await readBody(event);

  if(body.path == 'ssowzone'){
    if(envData.ssoWzone != 'ssowzone'){
      body.path = envData.ssoWzone
    }
  }
  
  const bodyReq = {"token": body.data.token, "app_secret" : envData.appSecret};
  
  // URL dari sumber data eksternal
  const externalApiUrl = 'https://api.wika.co.id/services/' + body.path;

  try {
    // Mengambil data dari sumber eksternal
    if(body.aksi == 'POST'){
      const response = await fetch(externalApiUrl, {
          method: 'POST',
          headers:{
              'Content-Type' : 'application/json',
              'Authorization': `Basic d2lrYV9lc2I6VzFrNDM1Qg==`
          },
          body: JSON.stringify(bodyReq),
      });
      
      const data = await response.json();
      console.log(data)

      // Mengembalikan data ke klien
      return {
        data
      };
    }else{
      const response = await fetch(externalApiUrl, {
        method: 'GET',
        headers:{
            'Authorization': `Basic d2lrYV9lc2I6VzFrNDM1Qg==`
        }
      });
      const data = await response.json();

      // Mengembalikan data ke klien 
      return {
        data
      };
    }
    
  } catch (err: any) {
    // Menangani error
    console.error(err);
    return {
      success: false,
      url: externalApiUrl,
      req: JSON.stringify(bodyReq),
      message: err.message,
    };
  }
});
