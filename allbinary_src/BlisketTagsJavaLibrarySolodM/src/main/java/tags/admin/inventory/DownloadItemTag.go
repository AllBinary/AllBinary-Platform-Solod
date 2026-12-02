//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage tags.admin.inventory
// jclass DownloadItemTag extends StoreValidationTransformTag
var DownloadItemTag__sinit int64 = 0
func DownloadItemTag__clinit() int64 {
	if (DownloadItemTag__sinit != 0) {
		return 0
	}
	DownloadItemTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func DownloadItemTag__initFields(this int64) int64 {
	return 0
	return 0
}
func DownloadItemTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DownloadItemTag__initFields(this)
	return 0
	return 0
}
func DownloadItemTag__new_0() int64 {
	DownloadItemTag__clinit()
	var this int64 = jnew(jcid_DownloadItemTag, jsize_DownloadItemTag)
	_ = this
	DownloadItemTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DownloadItemTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c16a3d2490d5, "No Such View Command: "), jr_strOf(jm_getCommand_0(this)))))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(DownloadItemTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_a94586ebf774, "Add Inventory Item Validation View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_3d3ba5af5b84, "views.admin.inventory.download.AddFileValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(DownloadItemTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_a7d60f024f81, "Delete Inventory Item Validation View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_8d4ca1b8d080, "views.admin.inventory.download.DeleteFileValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_EDIT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_9685b1a9f15a, "Edit Inventory Item Validation View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_cfd03ffad970, "views.admin.inventory.download.EditValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_NEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_40246eb6f2ff, "New Inventory Item Validation View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_e63dc1c71f46, "views.admin.inventory.download.NewValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(DownloadItemTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_cd26e7468c08, "Update Inventory Item Validation View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_1d15e4d9c957, "views.admin.inventory.download.UpdateFileValidationView"))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c16a3d2490d5, "No Such View Command: "), jr_strOf(jm_getCommand_0(this)))))
				if (jexc != 0) {
					break
				}
			}
			return StoreValidationTransformTag__m_doStartTag_0(this)
		}
		jthrow(Exception__new_1(jr_literal(&jls_c86cc543c8f7, "Command Null")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(DownloadItemTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return DownloadItemTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(DownloadItemTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return DownloadItemTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_c16a3d2490d5 int64 = 0
var jls_a94586ebf774 int64 = 0
var jls_3d3ba5af5b84 int64 = 0
var jls_a7d60f024f81 int64 = 0
var jls_8d4ca1b8d080 int64 = 0
var jls_9685b1a9f15a int64 = 0
var jls_cfd03ffad970 int64 = 0
var jls_40246eb6f2ff int64 = 0
var jls_e63dc1c71f46 int64 = 0
var jls_cd26e7468c08 int64 = 0
var jls_1d15e4d9c957 int64 = 0
var jls_c86cc543c8f7 int64 = 0

