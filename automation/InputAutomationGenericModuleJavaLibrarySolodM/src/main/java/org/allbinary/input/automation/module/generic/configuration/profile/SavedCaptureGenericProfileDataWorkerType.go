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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile
// jclass SavedCaptureGenericProfileDataWorkerType extends GenericProfileDataWorkerType
// jfield SavedCaptureGenericProfileDataWorkerType path lastFrame
var SavedCaptureGenericProfileDataWorkerType__sinit int64 = 0
var SavedCaptureGenericProfileDataWorkerType__sv_SAVED_CAPTURE int64 = 0
func SavedCaptureGenericProfileDataWorkerType__sget_SAVED_CAPTURE() int64 {
	SavedCaptureGenericProfileDataWorkerType__clinit()
	return SavedCaptureGenericProfileDataWorkerType__sv_SAVED_CAPTURE
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__sset_SAVED_CAPTURE(v int64) int64 {
	SavedCaptureGenericProfileDataWorkerType__clinit()
	SavedCaptureGenericProfileDataWorkerType__sv_SAVED_CAPTURE = v
	return v
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__clinit() int64 {
	if (SavedCaptureGenericProfileDataWorkerType__sinit != 0) {
		return 0
	}
	SavedCaptureGenericProfileDataWorkerType__sinit = 1
	GenericProfileDataWorkerType__clinit()
	SavedCaptureGenericProfileDataWorkerType__sv_SAVED_CAPTURE = SavedCaptureGenericProfileDataWorkerType__new_3(jr_concat(jr_literal(&jls_b9fbdcc51c93, "Saved "), jm_getName_0(InputImageType__sget_CAPTURE())), jr_literal(&jls_17fb2f694526, "c:\\share\\captures\\2\\"), 100)
	return 0
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__initFields(this int64) int64 {
	return 0
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__init_3(this int64, p_name int64, p_path int64, p_lastFrame int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_path int64 = p_path
	_ = l_path
	var l_lastFrame int64 = p_lastFrame
	_ = l_lastFrame
	GenericProfileDataWorkerType__init_1(this, l_name)
	if (jexc != 0) {
		return 0
	}
	SavedCaptureGenericProfileDataWorkerType__initFields(this)
	jm_setPath_1__hS(this, l_path)
	if (jexc != 0) {
		return 0
	}
	jm_setLastFrame_1__hI(this, l_lastFrame)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__new_3(p_name int64, p_path int64, p_lastFrame int64) int64 {
	SavedCaptureGenericProfileDataWorkerType__clinit()
	var this int64 = jnew(jcid_SavedCaptureGenericProfileDataWorkerType, jsize_SavedCaptureGenericProfileDataWorkerType)
	_ = this
	SavedCaptureGenericProfileDataWorkerType__init_3(this, p_name, p_path, p_lastFrame)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__m_getPath_0(this int64) int64 {
	return SavedCaptureGenericProfileDataWorkerType__uget_path(this)
	return 0
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__m_setPath_1__pS(this int64, p_path int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	SavedCaptureGenericProfileDataWorkerType__uset_path(this, l_path)
	return 0
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__m_getLastFrame_0(this int64) int64 {
	return SavedCaptureGenericProfileDataWorkerType__uget_lastFrame(this)
	return 0
	return 0
}
func SavedCaptureGenericProfileDataWorkerType__m_setLastFrame_1__pI(this int64, p_lastFrame int64) int64 {
	var l_lastFrame int64 = p_lastFrame
	_ = l_lastFrame
	SavedCaptureGenericProfileDataWorkerType__uset_lastFrame(this, l_lastFrame)
	return 0
	return 0
}
var jls_b9fbdcc51c93 int64 = 0
var jls_17fb2f694526 int64 = 0

