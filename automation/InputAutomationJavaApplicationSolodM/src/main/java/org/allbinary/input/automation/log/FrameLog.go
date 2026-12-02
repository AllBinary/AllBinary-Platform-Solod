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
// jpackage org.allbinary.input.automation.log
// jclass FrameLog extends Object
// jfield FrameLog frame infoStringBuffer actionsStringBuffer
var FrameLog__sinit int64 = 0
var FrameLog__sv_frameBytes int64 = 0
func FrameLog__sget_frameBytes() int64 {
	FrameLog__clinit()
	return FrameLog__sv_frameBytes
	return 0
}
func FrameLog__sset_frameBytes(v int64) int64 {
	FrameLog__clinit()
	FrameLog__sv_frameBytes = v
	return v
	return 0
}
var FrameLog__sv_info int64 = 0
func FrameLog__sget_info() int64 {
	FrameLog__clinit()
	return FrameLog__sv_info
	return 0
}
func FrameLog__sset_info(v int64) int64 {
	FrameLog__clinit()
	FrameLog__sv_info = v
	return v
	return 0
}
var FrameLog__sv_actions int64 = 0
func FrameLog__sget_actions() int64 {
	FrameLog__clinit()
	return FrameLog__sv_actions
	return 0
}
func FrameLog__sset_actions(v int64) int64 {
	FrameLog__clinit()
	FrameLog__sv_actions = v
	return v
	return 0
}
func FrameLog__clinit() int64 {
	if (FrameLog__sinit != 0) {
		return 0
	}
	FrameLog__sinit = 1
	Object__clinit()
	FrameLog__sv_frameBytes = jm_getBytes_0(jr_newString1(jr_literal(&jls_f514c8846bcd, "Frame: ")))
	FrameLog__sv_info = jm_getBytes_0(jr_newString1(jr_literal(&jls_51b3de30f180, "Info: \x0a")))
	FrameLog__sv_actions = jm_getBytes_0(jr_newString1(jr_literal(&jls_472de7bcca6d, "Actions: \x0a")))
	return 0
	return 0
}
func FrameLog__initFields(this int64) int64 {
	FrameLog__uset_infoStringBuffer(this, StringMaker__new_0())
	if (jexc != 0) {
		return 0
	}
	FrameLog__uset_actionsStringBuffer(this, StringMaker__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FrameLog__init_1(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FrameLog__initFields(this)
	FrameLog__uset_frame(this, l_frame)
	return 0
	return 0
}
func FrameLog__new_1(p_frame int64) int64 {
	FrameLog__clinit()
	var this int64 = jnew(jcid_FrameLog, jsize_FrameLog)
	_ = this
	FrameLog__init_1(this, p_frame)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FrameLog__m_addInfo_1__pS(this int64, p_infoString int64) int64 {
	var l_infoString int64 = p_infoString
	_ = l_infoString
	jm_append_1__hS(FrameLog__uget_infoStringBuffer(this), l_infoString)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FrameLog__m_addActions_1__pO(this int64, p_vectorOfStrings int64) int64 {
	var l_vectorOfStrings int64 = p_vectorOfStrings
	_ = l_vectorOfStrings
	var l_size int64 = jm_size_0(l_vectorOfStrings)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67990 bool = true
		_ = jfirst_N67990
		for {
			if (!jfirst_N67990) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67990 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_addAction_1__hO(this, jm_get_1__hI(l_vectorOfStrings, l_index))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FrameLog__m_addAction_1__pS(this int64, p_action int64) int64 {
	var l_action int64 = p_action
	_ = l_action
	jm_append_1__hS(FrameLog__uget_actionsStringBuffer(this), l_action)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(FrameLog__uget_actionsStringBuffer(this), jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FrameLog__m_write_0(this int64) int64 {
	var l_filePathStringBuffer int64 = StringMaker__new_0()
	_ = l_filePathStringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, ImageOutputData__sget_SAVE_PATH())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, LongUtil__s_fillIn_1__hS(jm_toString_0(FrameLog__uget_frame(this))))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, jr_literal(&jls_d0fb0bed82c6, ".txt"))
	if (jexc != 0) {
		return 0
	}
	var l_filePath int64 = jm_toString_0(l_filePathStringBuffer)
	_ = l_filePath
	if (jexc != 0) {
		return 0
	}
	var l_fileOutputStream int64 = FileOutputStream__new_1(File__new_1(l_filePath))
	_ = l_fileOutputStream
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hA(l_fileOutputStream, FrameLog__sget_frameBytes())
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hU(l_fileOutputStream, jm_getBytes_0(jm_toString_0(FrameLog__u_getFrame_0(this))))
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hC(l_fileOutputStream, 10)
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hA(l_fileOutputStream, FrameLog__sget_info())
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hU(l_fileOutputStream, jm_getBytes_0(jm_toString_0(FrameLog__uget_infoStringBuffer(this))))
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hC(l_fileOutputStream, 10)
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hA(l_fileOutputStream, FrameLog__sget_actions())
	if (jexc != 0) {
		return 0
	}
	jm_write_1__hU(l_fileOutputStream, jm_getBytes_0(jm_toString_0(FrameLog__uget_actionsStringBuffer(this))))
	if (jexc != 0) {
		return 0
	}
	jm_close_0(l_fileOutputStream)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FrameLog__m_getFrame_0(this int64) int64 {
	return FrameLog__uget_frame(this)
	return 0
	return 0
}
var jls_f514c8846bcd int64 = 0
var jls_51b3de30f180 int64 = 0
var jls_472de7bcca6d int64 = 0
var jls_d0fb0bed82c6 int64 = 0

