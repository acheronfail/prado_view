export async function api(path:string,body?:unknown,signal?:AbortSignal){
 const options=body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)};
 const response=await fetch(`api/${path}`,{...options,signal});
 if(!response.ok){
  const result=await response.json().catch(()=>({error:'The app could not complete that action.'}));
  throw new Error(result.error);
 }
 return response.status===202?null:response.json();
}
