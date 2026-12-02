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
// jclass ProgressRunnable extends ARunnable
// jfield ProgressRunnable midletActivity progressCanvas
var ProgressRunnable__sinit int64 = 0
func ProgressRunnable__clinit() int64 {
	if (ProgressRunnable__sinit != 0) {
		return 0
	}
	ProgressRunnable__sinit = 1
	ARunnable__clinit()
	return 0
	return 0
}
func ProgressRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func ProgressRunnable__init_2(this int64, p_midletActivity int64, p_progressCanvas int64) int64 {
	var l_midletActivity int64 = p_midletActivity
	_ = l_midletActivity
	var l_progressCanvas int64 = p_progressCanvas
	_ = l_progressCanvas
	ARunnable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ProgressRunnable__initFields(this)
	var l_midletActivity2 int64 = l_midletActivity
	_ = l_midletActivity2
	ProgressRunnable__uset_midletActivity(this, l_midletActivity2)
	ProgressRunnable__uset_progressCanvas(this, l_progressCanvas)
	return 0
	return 0
}
func ProgressRunnable__new_2(p_midletActivity int64, p_progressCanvas int64) int64 {
	ProgressRunnable__clinit()
	var this int64 = jnew(jcid_ProgressRunnable, jsize_ProgressRunnable)
	_ = this
	ProgressRunnable__init_2(this, p_midletActivity, p_progressCanvas)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProgressRunnable__m_run_0(this int64) int64 {
	return 0
	return 0
}

