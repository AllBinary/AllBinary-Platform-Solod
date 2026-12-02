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
// jpackage org.allbinary.system
// jclass Memory extends Object
var Memory__sinit int64 = 0
func Memory__clinit() int64 {
	if (Memory__sinit != 0) {
		return 0
	}
	Memory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Memory__initFields(this int64) int64 {
	return 0
	return 0
}
func Memory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return Memory__initFields(this)
	return 0
}
func Memory__new_0() int64 {
	Memory__clinit()
	var this int64 = jnew(jcid_Memory, jsize_Memory)
	_ = this
	Memory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Memory__s_getInfo_0() int64 {
	Memory__clinit()
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_maxUtilizedMemoryAvailable int64 = jm_maxMemory_0(Runtime__s_getRuntime_0())
	_ = l_maxUtilizedMemoryAvailable
	if (jexc != 0) {
		return 0
	}
	var l_memoryUsed int64 = jm_totalMemory_0(Runtime__s_getRuntime_0())
	_ = l_memoryUsed
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9a30219f656b, "APK Memory: Available: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hL(l_stringBuffer, l_maxUtilizedMemoryAvailable)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bc35ab27cca2, "/"))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hL(l_stringBuffer, jm_maxMemory_0(Runtime__s_getRuntime_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2028a7fa18b5, " Used: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hL(l_stringBuffer, l_memoryUsed)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd21417a719a, " Free: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hL(l_stringBuffer, jlsub(l_maxUtilizedMemoryAvailable, l_memoryUsed))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bc35ab27cca2, "/"))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hL(l_stringBuffer, jlsub(jm_maxMemory_0(Runtime__s_getRuntime_0()), l_memoryUsed))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_9a30219f656b int64 = 0
var jls_bc35ab27cca2 int64 = 0
var jls_2028a7fa18b5 int64 = 0
var jls_fd21417a719a int64 = 0

