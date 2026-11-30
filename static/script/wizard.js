/* Front-end onboarding demo. Data stays in this browser; connect the submit
   action and file fields to your server before using this for real uploads. */
const STORE_KEY = 'medicityDoctorOnboarding';
const DB_NAME = 'medicityDoctorFiles';
const DB_STORE = 'files';
const MAX_FILE = 5 * 1024 * 1024;

function readData(){try{return JSON.parse(localStorage.getItem(STORE_KEY))||{documents:[],experiences:[]}}catch{return{documents:[],experiences:[]}}}
function saveData(data){localStorage.setItem(STORE_KEY,JSON.stringify(data))}
function openDB(){return new Promise((resolve,reject)=>{const req=indexedDB.open(DB_NAME,1);req.onupgradeneeded=()=>req.result.createObjectStore(DB_STORE);req.onsuccess=()=>resolve(req.result);req.onerror=()=>reject(req.error)})}
async function storePhoto(file){const db=await openDB();return new Promise((resolve,reject)=>{const tx=db.transaction(DB_STORE,'readwrite');tx.objectStore(DB_STORE).put(file,'profilePhoto');tx.oncomplete=()=>resolve();tx.onerror=()=>reject(tx.error)})}
async function getPhoto(){try{const db=await openDB();return await new Promise((resolve,reject)=>{const req=db.transaction(DB_STORE).objectStore(DB_STORE).get('profilePhoto');req.onsuccess=()=>resolve(req.result||null);req.onerror=()=>reject(req.error)})}catch{return null}}
function escapeText(s){const d=document.createElement('div');d.textContent=s||'';return d.innerHTML}
function showList(el,items,kind){
  if(!el)return;
  if(!items.length){el.innerHTML='<div class="empty-list">Nothing added yet.</div>';return}
  el.innerHTML=items.map((item,i)=>`<div class="list-item"><div class="list-main"><strong>${escapeText(kind==='doc'?item.category:item.role)}</strong><small>${kind==='doc'?`${escapeText(item.name)}${item.remarks?' · '+escapeText(item.remarks):''}`:escapeText(item.period)}</small></div>${kind==='edit'?`<button class="remove-item" type="button" data-remove="${i}" aria-label="Remove">×</button>`:''}</div>`).join('');
}

const profileForm=document.getElementById('profileForm');
if(profileForm){
  const data=readData();
  const department=document.getElementById('department'),role=document.getElementById('role'),years=document.getElementById('years'),hospital=document.getElementById('hospital'),photo=document.getElementById('photo');
  if(data.profile){department.value=data.profile.department;role.value=data.profile.role;years.value=data.profile.years;hospital.value=data.profile.hospital;photo.required=false}
  profileForm.addEventListener('submit',async e=>{
    e.preventDefault();const file=photo.files[0];
    if(file&&(!file.type.startsWith('image/')||file.size>MAX_FILE)){alert('Choose a JPG or PNG image no larger than 5 MB.');return}
    if(!file&&!data.profile?.photoName){alert('Please choose a profile photo.');return}
    try{if(file)await storePhoto(file);const next=readData();next.profile={department:department.value,role:role.value.trim(),years:years.value,hospital:hospital.value.trim(),photoName:file?.name||next.profile?.photoName||''};saveData(next);location.href='certificates.html'}catch{alert('Could not save this profile in your browser. Please try a smaller photo.')}
  });
}

const docList=document.getElementById('documentList');
if(docList){
  let data=readData();showList(docList,data.documents,'doc');
  document.getElementById('addDocument').addEventListener('click',()=>{
    const category=document.getElementById('docCategory').value,remarks=document.getElementById('docRemarks').value.trim(),file=document.getElementById('docFile').files[0];
    if(!category){alert('Choose a document type.');return}if(!file){alert('Choose a file to add.');return}if(file.size>MAX_FILE){alert('Each file must be no larger than 5 MB.');return}
    data=readData();data.documents.push({category,remarks,name:file.name,size:file.size});saveData(data);showList(docList,data.documents,'doc');document.getElementById('docCategory').value='';document.getElementById('docRemarks').value='';document.getElementById('docFile').value='';
  });
  document.getElementById('toExperience').addEventListener('click',()=>{data=readData();if(!data.documents.length){alert('Add at least one certificate before continuing.');return}location.href='professional-experience.html'});
}

const experienceList=document.getElementById('experienceList');
if(experienceList){
  let data=readData();showList(experienceList,data.experiences,'edit');
  document.getElementById('addExperience').addEventListener('click',()=>{
    const role=document.getElementById('expRole').value.trim(),period=document.getElementById('expPeriod').value.trim();if(!role||!period){alert('Enter both the job title and period/hospital.');return}
    data=readData();data.experiences.push({role,period});saveData(data);showList(experienceList,data.experiences,'edit');document.getElementById('expRole').value='';document.getElementById('expPeriod').value='';
  });
  experienceList.addEventListener('click',e=>{const b=e.target.closest('[data-remove]');if(!b)return;data=readData();data.experiences.splice(Number(b.dataset.remove),1);saveData(data);showList(experienceList,data.experiences,'edit')});
  document.getElementById('toDashboard').addEventListener('click',()=>{data=readData();if(!data.experiences.length){alert('Add at least one professional experience before continuing.');return}location.href='doctor-dashboard.html'});
}

const summary=document.getElementById('summaryRole');
if(summary){
  const data=readData();if(!data.profile){location.replace('profile-setup.html')}else{
    document.getElementById('summaryRole').textContent=data.profile.role;
    document.getElementById('summaryDept').textContent=data.profile.department;
    document.getElementById('summaryYears').textContent=data.profile.years+' years';
    document.getElementById('summaryHospital').textContent=data.profile.hospital;
    document.getElementById('docCount').textContent=`${data.documents.length} document${data.documents.length===1?'':'s'} added`;
    document.getElementById('expCount').textContent=`${data.experiences.length} experience entr${data.experiences.length===1?'y':'ies'} added`;
    showList(document.getElementById('summaryDocuments'),data.documents,'doc');showList(document.getElementById('summaryExperience'),data.experiences,'exp');
    getPhoto().then(file=>{if(file){const image=document.getElementById('summaryPhoto');image.src=URL.createObjectURL(file)}});
    const submitted=localStorage.getItem(STORE_KEY+'_submitted');if(submitted){document.querySelector('.status-banner strong').textContent='Profile submitted';document.querySelector('.status-banner p').textContent='Your profile has been marked as submitted in this browser demo.';document.getElementById('submitProfile').textContent='Submitted ✓';document.getElementById('submitProfile').disabled=true}
    document.getElementById('submitProfile').addEventListener('click',()=>{localStorage.setItem(STORE_KEY+'_submitted','true');location.reload()});
  }
}
