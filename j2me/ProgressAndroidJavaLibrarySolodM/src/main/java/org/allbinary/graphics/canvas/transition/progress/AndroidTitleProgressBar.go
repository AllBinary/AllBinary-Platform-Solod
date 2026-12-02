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
// jpackage org.allbinary.graphics.canvas.transition.progress
// jclass AndroidTitleProgressBar extends ProgressCanvas
// jfield AndroidTitleProgressBar showTitleProgressBarRunnable dismissTitleProgressBarRunnable progressDialogPortionSetProgressRunnable progressDialogSetProgressRunnable progressActivity portion
var AndroidTitleProgressBar__sinit int64 = 0
func AndroidTitleProgressBar__clinit() int64 {
	if (AndroidTitleProgressBar__sinit != 0) {
		return 0
	}
	AndroidTitleProgressBar__sinit = 1
	ProgressCanvas__clinit()
	return 0
	return 0
}
func AndroidTitleProgressBar__initFields(this int64) int64 {
	AndroidTitleProgressBar__uset_showTitleProgressBarRunnable(this, ShowTitleProgressBarRunnable__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__uset_dismissTitleProgressBarRunnable(this, DismissTitleProgressBarRunnable__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__uset_progressDialogPortionSetProgressRunnable(this, TitleProgressBarPortionSetProgressRunnable__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__uset_progressDialogSetProgressRunnable(this, TitleProgressBarSetProgressRunnable__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__uset_progressActivity(this, NullProgressActivity__sget_NULL_PROGRESS_ACTIVITY())
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__uset_portion(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidTitleProgressBar__init_3(this int64, p_title int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
	var l_title int64 = p_title
	_ = l_title
	var l_backgroundBasicColor int64 = p_backgroundBasicColor
	_ = l_backgroundBasicColor
	var l_foregroundBasicColor int64 = p_foregroundBasicColor
	_ = l_foregroundBasicColor
	ProgressCanvas__init_3(this, l_title, l_backgroundBasicColor, l_foregroundBasicColor)
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__initFields(this)
	return 0
	return 0
}
func AndroidTitleProgressBar__new_3(p_title int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
	AndroidTitleProgressBar__clinit()
	var this int64 = jnew(jcid_AndroidTitleProgressBar, jsize_AndroidTitleProgressBar)
	_ = this
	AndroidTitleProgressBar__init_3(this, p_title, p_backgroundBasicColor, p_foregroundBasicColor)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidTitleProgressBar__m_init_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	AndroidTitleProgressBar__uset_progressActivity(this, l_activity)
	return 0
	return 0
}
func AndroidTitleProgressBar__m_isInitialized_0(this int64) int64 {
	if jt(jb((AndroidTitleProgressBar__uget_progressActivity(this) != NullProgressActivity__sget_NULL_PROGRESS_ACTIVITY()))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func AndroidTitleProgressBar__m_start_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(AndroidTitleProgressBar__uget_logUtil(this), jgetf_START(AndroidTitleProgressBar__uget_commonStrings(this)), this, jgetf_START_METHOD_NAME(AndroidTitleProgressBar__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		ProgressCanvas__m_start_0(this)
		if (jexc != 0) {
			break
		}
		jm_runOnUiThread_1__hO(AndroidTitleProgressBar__uget_progressActivity(this), AndroidTitleProgressBar__uget_showTitleProgressBarRunnable(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidTitleProgressBar__uget_logUtil(this), jgetf_EXCEPTION(AndroidTitleProgressBar__uget_commonStrings(this)), this, jgetf_START_METHOD_NAME(AndroidTitleProgressBar__uget_commonStrings(this)), l_e)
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
func AndroidTitleProgressBar__m_end_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(AndroidTitleProgressBar__uget_logUtil(this), jgetf_START(AndroidTitleProgressBar__uget_commonStrings(this)), this, jgetf_END_METHOD_NAME(AndroidTitleProgressBar__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_runOnUiThread_1__hO(AndroidTitleProgressBar__uget_progressActivity(this), AndroidTitleProgressBar__uget_dismissTitleProgressBarRunnable(this))
		if (jexc != 0) {
			break
		}
		ProgressCanvas__m_end_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidTitleProgressBar__uget_logUtil(this), jgetf_EXCEPTION(AndroidTitleProgressBar__uget_commonStrings(this)), this, jgetf_END_METHOD_NAME(AndroidTitleProgressBar__uget_commonStrings(this)), l_e)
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
func AndroidTitleProgressBar__m_addPortion_3__pISI(this int64, p_value int64, p_text int64, p_index int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	var l_text int64 = p_text
	_ = l_text
	var l_index int64 = p_index
	_ = l_index
	for {
		ProgressCanvas__m_addPortion_3__hISI(this, l_value, l_text, l_index)
		if (jexc != 0) {
			break
		}
		AndroidTitleProgressBar__uset_portion(this, l_value)
		jm_runOnUiThread_1__hO(AndroidTitleProgressBar__uget_progressActivity(this), AndroidTitleProgressBar__uget_progressDialogPortionSetProgressRunnable(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOUU(AndroidTitleProgressBar__uget_logUtil(this), jgetf_EXCEPTION(AndroidTitleProgressBar__uget_commonStrings(this)), this, AndroidTitleProgressBar__uget_ADD_PORTION(this), l_e)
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
func AndroidTitleProgressBar__m_addNormalPortion_2__pIS(this int64, p_value int64, p_text int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	var l_text int64 = p_text
	_ = l_text
	for {
		ProgressCanvas__m_addNormalPortion_2__hIS(this, l_value, l_text)
		if (jexc != 0) {
			break
		}
		AndroidTitleProgressBar__uset_portion(this, l_value)
		jm_runOnUiThread_1__hO(AndroidTitleProgressBar__uget_progressActivity(this), AndroidTitleProgressBar__uget_progressDialogPortionSetProgressRunnable(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOUU(AndroidTitleProgressBar__uget_logUtil(this), jgetf_EXCEPTION(AndroidTitleProgressBar__uget_commonStrings(this)), this, AndroidTitleProgressBar__uget_ADD_PORTION(this), l_e)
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
func AndroidTitleProgressBar__m_setValue_1__pI(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	for {
		ProgressCanvas__m_setValue_1__hI(this, l_value)
		if (jexc != 0) {
			break
		}
		jm_runOnUiThread_1__hO(AndroidTitleProgressBar__uget_progressActivity(this), AndroidTitleProgressBar__uget_progressDialogSetProgressRunnable(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidTitleProgressBar__uget_logUtil(this), jgetf_EXCEPTION(AndroidTitleProgressBar__uget_commonStrings(this)), this, jr_literal(&jls_a331995ce796, "setValue"), l_e)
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
func AndroidTitleProgressBar__m_waitUntilDisplayed_0(this int64) int64 {
	return 0
	return 0
}
func AndroidTitleProgressBar__m_paint_1__pO(this int64, p_graphics int64) int64 {
	var l_graphics int64 = p_graphics
	_ = l_graphics
	return 0
	return 0
}
// jclass TitleProgressBarSetProgressRunnable extends ProgressCanvas implements Runnable
// jfield TitleProgressBarSetProgressRunnable jouter androidTitleProgressBar
// jouter TitleProgressBarSetProgressRunnable AndroidTitleProgressBar
var TitleProgressBarSetProgressRunnable__sinit int64 = 0
func TitleProgressBarSetProgressRunnable__clinit() int64 {
	if (TitleProgressBarSetProgressRunnable__sinit != 0) {
		return 0
	}
	TitleProgressBarSetProgressRunnable__sinit = 1
	ProgressCanvas__clinit()
	return 0
	return 0
}
func TitleProgressBarSetProgressRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidTitleProgressBar__init_1(this int64, p_androidTitleProgressBar int64) int64 {
	var l_androidTitleProgressBar int64 = p_androidTitleProgressBar
	_ = l_androidTitleProgressBar
	ProgressCanvas__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__initFields(this)
	AndroidTitleProgressBar__uset_androidTitleProgressBar(this, l_androidTitleProgressBar)
	return 0
	return 0
}
func AndroidTitleProgressBar__new_1(p_androidTitleProgressBar int64) int64 {
	AndroidTitleProgressBar__clinit()
	var this int64 = jnew(jcid_AndroidTitleProgressBar, jsize_AndroidTitleProgressBar)
	_ = this
	AndroidTitleProgressBar__init_1(this, p_androidTitleProgressBar)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidTitleProgressBar__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_value int64 = jr_d2i(jm_getValue_0(AndroidTitleProgressBar__uget_androidTitleProgressBar(this)))
		_ = l_value
		if (jexc != 0) {
			break
		}
		jm_onTitleProgressBarSetProgress_1__hI(jgetf_progressActivity(AndroidTitleProgressBar__uget_androidTitleProgressBar(this)), l_value)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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
// jclass TitleProgressBarPortionSetProgressRunnable extends ProgressCanvas implements Runnable
// jfield TitleProgressBarPortionSetProgressRunnable jouter androidTitleProgressBar
// jouter TitleProgressBarPortionSetProgressRunnable AndroidTitleProgressBar
var TitleProgressBarPortionSetProgressRunnable__sinit int64 = 0
func TitleProgressBarPortionSetProgressRunnable__clinit() int64 {
	if (TitleProgressBarPortionSetProgressRunnable__sinit != 0) {
		return 0
	}
	TitleProgressBarPortionSetProgressRunnable__sinit = 1
	ProgressCanvas__clinit()
	return 0
	return 0
}
func TitleProgressBarPortionSetProgressRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidTitleProgressBar__init_1(this int64, p_androidTitleProgressBar int64) int64 {
	var l_androidTitleProgressBar int64 = p_androidTitleProgressBar
	_ = l_androidTitleProgressBar
	ProgressCanvas__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__initFields(this)
	AndroidTitleProgressBar__uset_androidTitleProgressBar(this, l_androidTitleProgressBar)
	return 0
	return 0
}
func AndroidTitleProgressBar__new_1(p_androidTitleProgressBar int64) int64 {
	AndroidTitleProgressBar__clinit()
	var this int64 = jnew(jcid_AndroidTitleProgressBar, jsize_AndroidTitleProgressBar)
	_ = this
	AndroidTitleProgressBar__init_1(this, p_androidTitleProgressBar)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidTitleProgressBar__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_value int64 = ji((jd2f(jd((jf(jm_getValue_0(AndroidTitleProgressBar__uget_androidTitleProgressBar(this))) + jf(jd2f(jd((jf(jm_getMaxValue_0(AndroidTitleProgressBar__uget_androidTitleProgressBar(this))) / jf(jgetf_portion(AndroidTitleProgressBar__uget_androidTitleProgressBar(this))))))))))))
		_ = l_value
		if (jexc != 0) {
			break
		}
		jm_onTitleProgressBarSetProgress_1__hI(jgetf_progressActivity(AndroidTitleProgressBar__uget_androidTitleProgressBar(this)), l_value)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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
// jclass ShowTitleProgressBarRunnable extends ProgressCanvas implements Runnable
// jfield ShowTitleProgressBarRunnable jouter androidTitleProgressBar
// jouter ShowTitleProgressBarRunnable AndroidTitleProgressBar
var ShowTitleProgressBarRunnable__sinit int64 = 0
func ShowTitleProgressBarRunnable__clinit() int64 {
	if (ShowTitleProgressBarRunnable__sinit != 0) {
		return 0
	}
	ShowTitleProgressBarRunnable__sinit = 1
	ProgressCanvas__clinit()
	return 0
	return 0
}
func ShowTitleProgressBarRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidTitleProgressBar__init_1(this int64, p_androidTitleProgressBar int64) int64 {
	var l_androidTitleProgressBar int64 = p_androidTitleProgressBar
	_ = l_androidTitleProgressBar
	ProgressCanvas__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__initFields(this)
	AndroidTitleProgressBar__uset_androidTitleProgressBar(this, l_androidTitleProgressBar)
	return 0
	return 0
}
func AndroidTitleProgressBar__new_1(p_androidTitleProgressBar int64) int64 {
	AndroidTitleProgressBar__clinit()
	var this int64 = jnew(jcid_AndroidTitleProgressBar, jsize_AndroidTitleProgressBar)
	_ = this
	AndroidTitleProgressBar__init_1(this, p_androidTitleProgressBar)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidTitleProgressBar__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_maxValue int64 = jr_d2i(jm_getMaxValue_0(AndroidTitleProgressBar__uget_androidTitleProgressBar(this)))
		_ = l_maxValue
		if (jexc != 0) {
			break
		}
		jm_onShowTitleProgressBar_2__hIZ(jgetf_progressActivity(AndroidTitleProgressBar__uget_androidTitleProgressBar(this)), l_maxValue, 0)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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
// jclass DismissTitleProgressBarRunnable extends ProgressCanvas implements Runnable
// jfield DismissTitleProgressBarRunnable jouter androidTitleProgressBar
// jouter DismissTitleProgressBarRunnable AndroidTitleProgressBar
var DismissTitleProgressBarRunnable__sinit int64 = 0
func DismissTitleProgressBarRunnable__clinit() int64 {
	if (DismissTitleProgressBarRunnable__sinit != 0) {
		return 0
	}
	DismissTitleProgressBarRunnable__sinit = 1
	ProgressCanvas__clinit()
	return 0
	return 0
}
func DismissTitleProgressBarRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidTitleProgressBar__init_1(this int64, p_androidTitleProgressBar int64) int64 {
	var l_androidTitleProgressBar int64 = p_androidTitleProgressBar
	_ = l_androidTitleProgressBar
	ProgressCanvas__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidTitleProgressBar__initFields(this)
	AndroidTitleProgressBar__uset_androidTitleProgressBar(this, l_androidTitleProgressBar)
	return 0
	return 0
}
func AndroidTitleProgressBar__new_1(p_androidTitleProgressBar int64) int64 {
	AndroidTitleProgressBar__clinit()
	var this int64 = jnew(jcid_AndroidTitleProgressBar, jsize_AndroidTitleProgressBar)
	_ = this
	AndroidTitleProgressBar__init_1(this, p_androidTitleProgressBar)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidTitleProgressBar__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		jm_onDismissTitleProgressBar_0(jgetf_progressActivity(AndroidTitleProgressBar__uget_androidTitleProgressBar(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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
var jls_a331995ce796 int64 = 0

