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
// jpackage tags.generic.address.billing
// jclass BillingAddressTag extends StoreValidationTransformTag
var BillingAddressTag__sinit int64 = 0
func BillingAddressTag__clinit() int64 {
	if (BillingAddressTag__sinit != 0) {
		return 0
	}
	BillingAddressTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func BillingAddressTag__initFields(this int64) int64 {
	return 0
	return 0
}
func BillingAddressTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BillingAddressTag__initFields(this)
	return 0
	return 0
}
func BillingAddressTag__new_0() int64 {
	BillingAddressTag__clinit()
	var this int64 = jnew(jcid_BillingAddressTag, jsize_BillingAddressTag)
	_ = this
	BillingAddressTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BillingAddressTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_bc41c6f7ea0b, "views.generic.address.billing.ValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_EDIT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_a44ef4bccf96, "views.generic.address.billing.EditValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_NEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_37f1632ff206, "views.generic.address.billing.NewValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(BillingAddressTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_eb1054044c08, "views.generic.address.billing.AddValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(BillingAddressTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_7e4021646759, "views.generic.address.billing.DeleteValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), BillingAddressData__sget_SELECT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_27c1eaec2238, "views.generic.address.billing.SelectValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), BillingAddressData__sget_SETTOSHIPPINGADDRESS()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_7d19740f52a5, "Basic Billing Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_fcaf69d60cf0, "views.generic.address.billing.SetValidationView"))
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
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(BillingAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return BillingAddressTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(BillingAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return BillingAddressTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_7d19740f52a5 int64 = 0
var jls_bc41c6f7ea0b int64 = 0
var jls_a44ef4bccf96 int64 = 0
var jls_37f1632ff206 int64 = 0
var jls_eb1054044c08 int64 = 0
var jls_7e4021646759 int64 = 0
var jls_27c1eaec2238 int64 = 0
var jls_fcaf69d60cf0 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

