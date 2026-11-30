/* ==========================================================================
   MEDICITY DOCTOR DASHBOARD - INTERACTIVE SCRIPT
   ========================================================================== */

document.addEventListener('DOMContentLoaded', () => {

    // --- DOM Elements ---
    const notifBtn = document.getElementById('notifBtn');
     const notifDropdown = document.getElementById('notifDropdown');
     const editProfileBtn = document.getElementById('editProfileBtn');
     const editProfileModal = document.getElementById('editProfileModal');
    const closeProfileModal = document.getElementById('closeProfileModal');
     const cancelProfileModal = document.getElementById('cancelProfileModal');
     const profileEditForm = document.getElementById('profileEditForm');

     const fileInput = document.getElementById('fileInput');
    const selectedFileTag = document.getElementById('selectedFileTag');
    const selectedFileName = document.getElementById('selectedFileName');
   // const cancelFileBtn = document.getElementById('cancelFileBtn');
    const documentForm = document.getElementById('documentForm');
    const remarksInput = document.getElementById('remarksInput');
    const documentList = document.getElementById('documentList');

    const addExpBtn = document.getElementById('addExpBtn');
    const addExpModal = document.getElementById('addExpModal');
    const closeExpModal = document.getElementById('closeExpModal');
    const cancelExpModal = document.getElementById('cancelExpModal');
     const expAddForm = document.getElementById('expAddForm');
    // const experienceList = document.getElementById('experienceList');

    const completionFill = document.getElementById('completionFill');
    const completionText = document.getElementById('completionText');
    const completionBadge = document.getElementById('completionBadge');
    const signOutBtn = document.getElementById('signOutBtn');

    const updateProfilePhotobtn = document.getElementById("changeAvatarBtn");
    const updatePhotoModal = document.getElementById("updatePhotoModal");
      const closeUpdatePhotoModal = document.getElementById('closeUpdatePhotoModal');
     const cancelUpdatePhotoModal = document.getElementById('cancelUpdatePhotoModal');
    const updatePhotoBtn = document.getElementById('updatePhotoBtn');
  const newPhoto= document.getElementById("newPhoto")
  const updatePhotoForm = document.getElementById("updatePhotoForm")
    // State
    let profileCompletionPercentage = 85;

    // --- 1. Notification Dropdown Toggle ---
    notifBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        notifDropdown.classList.toggle('active');
    });

    document.addEventListener('click', () => {
        notifDropdown.classList.remove('active');
    });

    notifDropdown.addEventListener('click', (e) => e.stopPropagation());

    // --- 2. Edit Profile Modal Handler ---
    editProfileBtn.addEventListener('click', () => {
        editProfileModal.classList.add('active');
    });

    const closeProfileModalFunc = () => {
        editProfileModal.classList.remove('active');
    };

    closeProfileModal.addEventListener('click', closeProfileModalFunc);
    cancelProfileModal.addEventListener('click', closeProfileModalFunc);


    fileInput.addEventListener('change', (e) => {
        if (e.target.files.length > 0) {
            handleFileSelection(e.target.files[0]);
        }
    });

    // --- 5. Add Professional Experience ---
    addExpBtn.addEventListener('click', () => {
        addExpModal.classList.add('active');
    });

    const closeExpModalFunc = () => {
        addExpModal.classList.remove('active');
    };

    closeExpModal.addEventListener('click', closeExpModalFunc);
    cancelExpModal.addEventListener('click', closeExpModalFunc);

    expAddForm.addEventListener('submit', async function(e){
        e.preventDefault();


const showError = document.getElementById("showError");
    try {
        const response = await fetch("/doctor/addExperience", {
            method: "POST",
            credentials: "include",
            body: new FormData(expAddForm)
        });
        // Handle responses that aren't JSON as an error too.
        const data = await response.json().catch(() => ({}));

        if (!response.ok || !data.success) {
            throw new Error(data.message || "Could not add your experience. try again");
        }

        window.location.href ="/doctor/dashboard";
            showToast('Professional experience added!', 'success');

    } catch (error) {
        showError.textContent = error.message || "Something went wrong. Please try again.";
        showError.hidden = false;
    }finally{
           document.getElementById('newExpRole').value = '';
            document.getElementById('newExpPeriod').value = '';
            document.getElementById('newExpHospital').value = '';
    }      
    });

//updATE profile photo

 updateProfilePhotobtn.addEventListener('click', () => {
        updatePhotoModal.classList.add('active');
    });

    const closeUpdatePhotoModalFunc = () => {
        updatePhotoModal.classList.remove('active');
    };

    closeUpdatePhotoModal.addEventListener('click', closeUpdatePhotoModalFunc);
    cancelUpdatePhotoModal.addEventListener('click', closeUpdatePhotoModalFunc);


    updatePhotoForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const originalPhotoBtnHTML = updatePhotoBtn.innerHTML;

        // Show uploading state
        updatePhotoBtn.innerHTML = '<i class="fa-solid fa-spinner fa-spin"></i> Uploading...';
        updatePhotoBtn.disabled = true;

       try {
        const response = await fetch("/doctor/updateProfilePhoto", {
            method: "POST",
            credentials: "include",
            body: new FormData(updatePhotoForm)
        });
        // Handle responses that aren't JSON as an error too.
        const data = await response.json().catch(() => ({}));

        if (!response.ok || !data.success) {
            throw new Error(data.message || "Upload failed. try again");
        }
        closeUpdatePhotoModalFunc();

     document.getElementById('profileAvatarImg').src = data.profilePhoto;

     
        showToast('Profile photo updated!', 'success');
    } catch (error) {
        showToast('Could not upload profile photo.', 'error');
        console.error(error);
    } finally {
            newPhoto.value = '';
            updatePhotoBtn.innerHTML = originalPhotoBtnHTML;
            updatePhotoBtn.disabled = false;
 }
    });

    // --- Sign Out Action ---
    signOutBtn.addEventListener('click', () => {
        if (confirm('Are you sure you want to sign out of MediCity?')) {
            showToast('Signing out...', 'info');
            setTimeout(() => {
                alert('Signed out successfully.');
            }, 800);
        }
    });


  documentForm.addEventListener("submit", async function (event) {
event.preventDefault();

 const submitBtn = document.getElementById('submitUploadBtn');
        const originalBtnHTML = submitBtn.innerHTML;

        // Show uploading state
        submitBtn.innerHTML = '<i class="fa-solid fa-spinner fa-spin"></i> Updating...';
        submitBtn.disabled = true;
const formError = document.getElementById("formError");
    try {
        const response = await fetch("/doctor/uploadDocument", {
            method: "POST",
            credentials: "include",
            body: new FormData(documentForm)
        });
        // Handle responses that aren't JSON as an error too.
        const data = await response.json().catch(() => ({}));

        if (!response.ok || !data.success) {
            throw new Error(data.message || "Could not save your document. try again");
        }

        window.location.href ="/doctor/dashboard";
    } catch (error) {
        formError.textContent = error.message || "Something went wrong. Please try again.";
        formError.hidden = false;
    }finally{
            submitBtn.innerHTML = originalBtnHTML;
            submitBtn.disabled = false;
 
    }
});

function formatDocumentCategory(category) {

    switch (category) {

        case "doctor_certificate":
            return "Medical Certificate";

        case "identity_proof":
            return "Identity Proof";

        case "experience_proof":
            return "Proof of Experience";

        case "profile_photo":
            return "Profile Photo";

        default:
            return category || "Document";
    }
}

 //  DELETE DOCUMENT

async function removeDocument(fileID,button) {

    if (!fileID) {
        return;
    }

    const confirmed =
        confirm("Are you sure you want to remove this document?");

    if (!confirmed) {
        return;
    }

    try {

        const response = await fetch(
            `/doctor/deleteDocument/${fileID}`,
            {
                method: "DELETE",
                credentials: "include"
            }
        );

        const data = await response.json();

        if (!response.ok || !data.success) {
            throw new Error(
                data.message ||
                "Failed to remove document"
            );
        }
 button.closest(".document-item")?.remove();

    const hasdocument = document.querySelector(".document-item");
    const emptyMessage = document.querySelector(".document-empty");

if (!hasdocument && emptyMessage) {
  Object.assign(emptyMessage.style, {
    display: "flex",
    position: "relative",
    minHeight: "60px",
    padding: "10px 31px 10px 12px",
    borderRadius: "11px",
    background: "#f0f2f3",
    alignItems: "center",
    justifyContent: "space-between",
    gap: "8px"
  });
}


    showToast("Document removed successfully.", "success");
    } catch (error) {

        showToast(
            error.message ||
            "Failed to remove document.",
            "error"
        );
    }

}

//REMOVE EXPERIENCE
 async function removeExperience(experienceID, button) {
  if (!experienceID) return;

  if (!confirm("Are you sure you want to remove this experience?")) {
    return;
  }

  try {
    const response = await fetch(
      `/doctor/deleteExperience/${encodeURIComponent(experienceID)}`,
      {
        method: "DELETE",
        credentials: "include"
      }
    );

    const data = await response.json();

    if (!response.ok || !data.success) {
      throw new Error("Failed to remove experience");
    }

    button.closest(".exp-item")?.remove();

    const hasexp = document.querySelector(".exp-item");
    const emptyMessage = document.querySelector(".exp-empty");

if (!hasexp && emptyMessage) {
  Object.assign(emptyMessage.style, {
    display: "flex",
    position: "relative",
    minHeight: "54px",
    padding: "10px 31px 10px 12px",
    borderRadius: "11px",
    background: "#f5f7f8",
    alignItems: "center",
    justifyContent: "space-between",
    gap: "8px"
  });
}
  } catch (error) {
    console.error(error);
    showToast("Failed to remove experience.", "error");
  }
}
//UPLOAD PROFILE


profileEditForm.addEventListener('submit', async function(e){
e.preventDefault();
try{
const response = await fetch("/doctor/updateDoctorProfile", {
method : "POST",
credentials: "include",
body: new FormData(profileEditForm)
});

        const data = await response.json().catch(() => ({}));

        if(!response.ok || !data.success){
            throw new Error(data.message || "could not update profile. try again");
        }
    window.location.href ="/doctor/dashboard";
            showToast('Profile updated successfully', 'success');
        

}catch(error){
      showError.textContent = error.message || "Something went wrong. Please try again.";
        showError.hidden = false;
}finally{
}

});

function escapeHtml(value) {

    if (value === null || value === undefined) {
        return "";
    }

    const div = document.createElement("div");

    div.textContent = String(value);

    return div.innerHTML;
}


function showToast(message, type = "success") {

    const container =
        document.getElementById("toastContainer");

    if (!container) {
        return;
    }

    const toast =
        document.createElement("div");

    toast.className =
        `toast ${type}`;

    toast.textContent = message;

    container.appendChild(toast);

    setTimeout(() => {
        toast.remove();
    }, 4000);
}

});

