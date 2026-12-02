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
// jpackage tags.admin.storefront
// jclass StoreFrontTag extends StoreValidationTransformTag
var StoreFrontTag__sinit int64 = 0
func StoreFrontTag__clinit() int64 {
	if (StoreFrontTag__sinit != 0) {
		return 0
	}
	StoreFrontTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func StoreFrontTag__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontTag__initFields(this)
	return 0
	return 0
}
func StoreFrontTag__new_0() int64 {
	StoreFrontTag__clinit()
	var this int64 = jnew(jcid_StoreFrontTag, jsize_StoreFrontTag)
	_ = this
	StoreFrontTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(StoreFrontTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_a4d7b4e6b117, "Add Validation StoreFront View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_b66b396816a0, "views.admin.storefront.AddValidationStoreFrontView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_EDIT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_9a679f2fc510, "Edit Validation StoreFront View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_12c8ae26f87d, "views.admin.storefront.EditValidationStoreFrontView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(StoreFrontTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_178c049f6cd8, "Update Validation StoreFront View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_1f75a7a6cd77, "views.admin.storefront.UpdateValidationStoreFrontView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(StoreFrontTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_71f373435513, "Delete Validation StoreFront View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_1205aa24604c, "views.admin.storefront.DeleteValidationStoreFrontView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_BACKUP()) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_RESTORE()) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DROP(StoreFrontTag__uget_commonStrings(this))) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_CREATE(StoreFrontTag__uget_commonStrings(this))) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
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
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(StoreFrontTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StoreFrontTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(StoreFrontTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StoreFrontTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_a4d7b4e6b117 int64 = 0
var jls_b66b396816a0 int64 = 0
var jls_ba533aa56c74 int64 = 0
var jls_9a679f2fc510 int64 = 0
var jls_12c8ae26f87d int64 = 0
var jls_178c049f6cd8 int64 = 0
var jls_1f75a7a6cd77 int64 = 0
var jls_71f373435513 int64 = 0
var jls_1205aa24604c int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

