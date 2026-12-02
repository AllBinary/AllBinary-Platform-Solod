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
// jpackage org.allbinary.logic.io
// jclass AbFileInputStream extends InputStream
// jfield AbFileInputStream fileInputStream
var AbFileInputStream__sinit int64 = 0
func AbFileInputStream__clinit() int64 {
	if (AbFileInputStream__sinit != 0) {
		return 0
	}
	AbFileInputStream__sinit = 1
	InputStream__clinit()
	return 0
	return 0
}
func AbFileInputStream__initFields(this int64) int64 {
	return 0
	return 0
}
func AbFileInputStream__init_1(this int64, p_fileInputStream int64) int64 {
	var l_fileInputStream int64 = p_fileInputStream
	_ = l_fileInputStream
	InputStream__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbFileInputStream__initFields(this)
	AbFileInputStream__uset_fileInputStream(this, l_fileInputStream)
	return 0
	return 0
}
func AbFileInputStream__new_1(p_fileInputStream int64) int64 {
	AbFileInputStream__clinit()
	var this int64 = jnew(jcid_AbFileInputStream, jsize_AbFileInputStream)
	_ = this
	AbFileInputStream__init_1(this, p_fileInputStream)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbFileInputStream__m_mark_1__pI(this int64, p_readlimit int64) int64 {
	var l_readlimit int64 = p_readlimit
	_ = l_readlimit
	jm_mark_1__hI(AbFileInputStream__uget_fileInputStream(this), l_readlimit)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbFileInputStream__m_markSupported_0(this int64) int64 {
	return jm_markSupported_0(AbFileInputStream__uget_fileInputStream(this))
	return 0
	return 0
}
func AbFileInputStream__m_reset_0(this int64) int64 {
	jm_reset_0(AbFileInputStream__uget_fileInputStream(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbFileInputStream__m_available_0(this int64) int64 {
	return jm_available_0(AbFileInputStream__uget_fileInputStream(this))
	return 0
	return 0
}
func AbFileInputStream__m_close_0(this int64) int64 {
	jm_close_0(AbFileInputStream__uget_fileInputStream(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbFileInputStream__m_getChannel_0(this int64) int64 {
	return jm_getChannel_0(AbFileInputStream__uget_fileInputStream(this))
	return 0
	return 0
}
func AbFileInputStream__m_read_0(this int64) int64 {
	return jm_read_0(AbFileInputStream__uget_fileInputStream(this))
	return 0
	return 0
}
func AbFileInputStream__m_read_1__pA(this int64, p_b int64) int64 {
	var l_b int64 = p_b
	_ = l_b
	return jm_read_1__hA(AbFileInputStream__uget_fileInputStream(this), l_b)
	return 0
	return 0
}
func AbFileInputStream__m_read_3__pAII(this int64, p_buffer int64, p_offset int64, p_count int64) int64 {
	var l_buffer int64 = p_buffer
	_ = l_buffer
	var l_offset int64 = p_offset
	_ = l_offset
	var l_count int64 = p_count
	_ = l_count
	return jm_read_3__hAII(AbFileInputStream__uget_fileInputStream(this), l_buffer, l_offset, l_count)
	return 0
	return 0
}
func AbFileInputStream__m_skip_1__pL(this int64, p_n int64) int64 {
	var l_n int64 = p_n
	_ = l_n
	return jm_skip_1__hL(AbFileInputStream__uget_fileInputStream(this), l_n)
	return 0
	return 0
}

