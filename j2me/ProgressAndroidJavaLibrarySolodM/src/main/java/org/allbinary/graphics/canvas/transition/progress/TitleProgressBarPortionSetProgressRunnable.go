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
// jclass TitleProgressBarPortionSetProgressRunnable extends ProgressRunnable
// jfield TitleProgressBarPortionSetProgressRunnable logUtil
var TitleProgressBarPortionSetProgressRunnable__sinit int64 = 0
func TitleProgressBarPortionSetProgressRunnable__clinit() int64 {
	if (TitleProgressBarPortionSetProgressRunnable__sinit != 0) {
		return 0
	}
	TitleProgressBarPortionSetProgressRunnable__sinit = 1
	ProgressRunnable__clinit()
	return 0
	return 0
}
func TitleProgressBarPortionSetProgressRunnable__initFields(this int64) int64 {
	TitleProgressBarPortionSetProgressRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleProgressBarPortionSetProgressRunnable__init_2(this int64, p_midletActivity int64, p_progressCanvas int64) int64 {
	var l_midletActivity int64 = p_midletActivity
	_ = l_midletActivity
	var l_progressCanvas int64 = p_progressCanvas
	_ = l_progressCanvas
	ProgressRunnable__init_2(this, l_midletActivity, l_progressCanvas)
	if (jexc != 0) {
		return 0
	}
	TitleProgressBarPortionSetProgressRunnable__initFields(this)
	return 0
	return 0
}
func TitleProgressBarPortionSetProgressRunnable__new_2(p_midletActivity int64, p_progressCanvas int64) int64 {
	TitleProgressBarPortionSetProgressRunnable__clinit()
	var this int64 = jnew(jcid_TitleProgressBarPortionSetProgressRunnable, jsize_TitleProgressBarPortionSetProgressRunnable)
	_ = this
	TitleProgressBarPortionSetProgressRunnable__init_2(this, p_midletActivity, p_progressCanvas)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleProgressBarPortionSetProgressRunnable__m_run_0(this int64) int64 {
	for {
		var l_progressCanvas int64 = TitleProgressBarPortionSetProgressRunnable__uget_progressCanvas(this)
		_ = l_progressCanvas
		jm_onSetProgress_2__hIS(TitleProgressBarPortionSetProgressRunnable__uget_midletActivity(this), jr_d2i((jd2f(jd((jf(jm_getValue_0(TitleProgressBarPortionSetProgressRunnable__uget_progressCanvas(this))) + jf(jd2f(jd((jf(jm_getMaxValue_0(TitleProgressBarPortionSetProgressRunnable__uget_progressCanvas(this))) / jf(jd2f(jl2d(jm_getPortion_0(l_progressCanvas))))))))))))), jm_getText_0(TitleProgressBarPortionSetProgressRunnable__uget_progressCanvas(this)))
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
		jm_put_4__hSOSU(TitleProgressBarPortionSetProgressRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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

