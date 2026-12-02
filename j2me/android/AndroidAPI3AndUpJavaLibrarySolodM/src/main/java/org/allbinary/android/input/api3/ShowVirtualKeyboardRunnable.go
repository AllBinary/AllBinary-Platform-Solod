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
// jclass ShowVirtualKeyboardRunnable extends Object implements Runnable
// jfield ShowVirtualKeyboardRunnable logUtil activity
var ShowVirtualKeyboardRunnable__sinit int64 = 0
func ShowVirtualKeyboardRunnable__clinit() int64 {
	if (ShowVirtualKeyboardRunnable__sinit != 0) {
		return 0
	}
	ShowVirtualKeyboardRunnable__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ShowVirtualKeyboardRunnable__initFields(this int64) int64 {
	ShowVirtualKeyboardRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShowVirtualKeyboardRunnable__init_1(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShowVirtualKeyboardRunnable__initFields(this)
	ShowVirtualKeyboardRunnable__uset_activity(this, l_activity)
	return 0
	return 0
}
func ShowVirtualKeyboardRunnable__new_1(p_activity int64) int64 {
	ShowVirtualKeyboardRunnable__clinit()
	var this int64 = jnew(jcid_ShowVirtualKeyboardRunnable, jsize_ShowVirtualKeyboardRunnable)
	_ = this
	ShowVirtualKeyboardRunnable__init_1(this, p_activity)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShowVirtualKeyboardRunnable__m_run_0(this int64) int64 {
	for {
		var l_inputMethodManager int64 = jm_getSystemService_1__hU(ShowVirtualKeyboardRunnable__uget_activity(this), Context__sget_INPUT_METHOD_SERVICE())
		_ = l_inputMethodManager
		if (jexc != 0) {
			break
		}
		var l_viewCompositeInterface int64 = ShowVirtualKeyboardRunnable__uget_activity(this)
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
		jm_toggleSoftInputFromWindow_3__hUUI(l_inputMethodManager, jm_getWindowToken_0(l_view), InputMethodManager__sget_SHOW_FORCED(), 0)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(ShowVirtualKeyboardRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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

