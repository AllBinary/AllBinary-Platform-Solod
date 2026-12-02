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
// jpackage org.allbinary.android.input.api3
// jclass HideVirtualKeyboardRunnable extends Object implements Runnable
// jfield HideVirtualKeyboardRunnable logUtil activity
var HideVirtualKeyboardRunnable__sinit int64 = 0
func HideVirtualKeyboardRunnable__clinit() int64 {
	if (HideVirtualKeyboardRunnable__sinit != 0) {
		return 0
	}
	HideVirtualKeyboardRunnable__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func HideVirtualKeyboardRunnable__initFields(this int64) int64 {
	HideVirtualKeyboardRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HideVirtualKeyboardRunnable__init_1(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HideVirtualKeyboardRunnable__initFields(this)
	HideVirtualKeyboardRunnable__uset_activity(this, l_activity)
	return 0
	return 0
}
func HideVirtualKeyboardRunnable__new_1(p_activity int64) int64 {
	HideVirtualKeyboardRunnable__clinit()
	var this int64 = jnew(jcid_HideVirtualKeyboardRunnable, jsize_HideVirtualKeyboardRunnable)
	_ = this
	HideVirtualKeyboardRunnable__init_1(this, p_activity)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HideVirtualKeyboardRunnable__m_run_0(this int64) int64 {
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_inputMethodManager int64 = jm_getSystemService_1__hU(HideVirtualKeyboardRunnable__uget_activity(this), Context__sget_INPUT_METHOD_SERVICE())
		_ = l_inputMethodManager
		if (jexc != 0) {
			break
		}
		var l_viewCompositeInterface int64 = HideVirtualKeyboardRunnable__uget_activity(this)
		_ = l_viewCompositeInterface
		if jt(jb((l_viewCompositeInterface == 0))) {
			ForcedLogUtil__s_log_2__hSO(jr_literal(&jls_bb4edbbd7f26, "Activity Null"), this)
			if (jexc != 0) {
				break
			}
		}
		var l_view int64 = jm_getView_0(l_viewCompositeInterface)
		_ = l_view
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getWindowToken_0(l_view) == 0))) {
			jm_putF_3__hSOS(HideVirtualKeyboardRunnable__uget_logUtil(this), jr_literal(&jls_8a16517a59c7, "Unable to hide virtual keyboard as window token is null - This usually happens during loading when the view is not attached to a window"), this, jgetf_RUN(l_commonStrings))
			if (jexc != 0) {
				break
			}
			return 0
		}
		var l_token int64 = jm_getWindowToken_0(l_view)
		_ = l_token
		if (jexc != 0) {
			break
		}
		jm_hideSoftInputFromWindow_2__hOI(l_inputMethodManager, l_token, 0)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(HideVirtualKeyboardRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_bb4edbbd7f26 int64 = 0
var jls_8a16517a59c7 int64 = 0

