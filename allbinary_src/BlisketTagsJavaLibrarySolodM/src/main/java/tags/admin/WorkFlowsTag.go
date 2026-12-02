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
// jpackage tags.admin
// jclass WorkFlowsTag extends StoreValidationTransformTag
var WorkFlowsTag__sinit int64 = 0
func WorkFlowsTag__clinit() int64 {
	if (WorkFlowsTag__sinit != 0) {
		return 0
	}
	WorkFlowsTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func WorkFlowsTag__initFields(this int64) int64 {
	return 0
	return 0
}
func WorkFlowsTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkFlowsTag__initFields(this)
	return 0
	return 0
}
func WorkFlowsTag__new_0() int64 {
	WorkFlowsTag__clinit()
	var this int64 = jnew(jcid_WorkFlowsTag, jsize_WorkFlowsTag)
	_ = this
	WorkFlowsTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowsTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_NEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_e33a65c41146, "New WorkFlow View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_660ea7db5141, "views.admin.workflow.NewView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(WorkFlowsTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_e6ebea436808, "Add Validation WorkFlow View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_2b2d7567e285, "views.admin.workflow.AddValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_8406beb777ef, "Validation WorkFlow View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_e471303d3aea, "views.admin.workflow.WorkflowsValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_EDIT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_8406beb777ef, "Validation WorkFlow View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_f21e4ade88a5, "views.admin.workflow.EditValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(WorkFlowsTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_e35fd434a8ad, "Update Validation WorkFlow View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_7ffc8953e529, "views.admin.workflow.UpdateValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(WorkFlowsTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_8f6dc30e87f7, "Delete Validation WorkFlow View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_d1fe4297986d, "views.admin.workflow.DeleteValidationView"))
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
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DROP(WorkFlowsTag__uget_commonStrings(this))) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_CREATE(WorkFlowsTag__uget_commonStrings(this))) == 0))) {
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
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(WorkFlowsTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return WorkFlowsTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e33a65c41146 int64 = 0
var jls_660ea7db5141 int64 = 0
var jls_e6ebea436808 int64 = 0
var jls_2b2d7567e285 int64 = 0
var jls_8406beb777ef int64 = 0
var jls_e471303d3aea int64 = 0
var jls_f21e4ade88a5 int64 = 0
var jls_e35fd434a8ad int64 = 0
var jls_7ffc8953e529 int64 = 0
var jls_8f6dc30e87f7 int64 = 0
var jls_d1fe4297986d int64 = 0
var jls_ba533aa56c74 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

