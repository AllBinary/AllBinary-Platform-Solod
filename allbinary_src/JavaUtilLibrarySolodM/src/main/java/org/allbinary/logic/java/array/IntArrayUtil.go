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
// jpackage org.allbinary.logic.java.array
// jclass IntArrayUtil extends Object
var IntArrayUtil__sinit int64 = 0
func IntArrayUtil__clinit() int64 {
	if (IntArrayUtil__sinit != 0) {
		return 0
	}
	IntArrayUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func IntArrayUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func IntArrayUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	IntArrayUtil__initFields(this)
	return 0
	return 0
}
func IntArrayUtil__new_0() int64 {
	IntArrayUtil__clinit()
	var this int64 = jnew(jcid_IntArrayUtil, jsize_IntArrayUtil)
	_ = this
	IntArrayUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func IntArrayUtil__s_toString_1__pA(p_array int64) int64 {
	IntArrayUtil__clinit()
	var l_array int64 = p_array
	_ = l_array
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N66099 bool = true
		_ = jfirst_N66099
		for {
			if (!jfirst_N66099) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66099 = false
			if (!jt(jb((l_index < jr_alen(l_array))))) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, jr_aget(l_array, l_index))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < jr_alen(l_array)))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50ad1c011bfe, ", "))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func IntArrayUtil__s_toString_1__pA(p_array int64) int64 {
	IntArrayUtil__clinit()
	var l_array int64 = p_array
	_ = l_array
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N66405 bool = true
		_ = jfirst_N66405
		for {
			if (!jfirst_N66405) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66405 = false
			if (!jt(jb((l_index < jr_alen(l_array))))) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8cc2730ce597, "{"))
			if (jexc != 0) {
				break
			}
			{
				var l_index2 int64 = 0
				_ = l_index2
				var jfirst_N66440 bool = true
				_ = jfirst_N66440
				for {
					if (!jfirst_N66440) {
						l_index2 = ji((l_index2 + 1))
					}
					jfirst_N66440 = false
					if (!jt(jb((l_index2 < jr_alen(jr_aget(l_array, l_index)))))) {
						break
					}
					jm_appendint_1__hU(l_stringBuffer, ji(jr_aget(jr_aget(l_array, l_index), l_index2)))
					if (jexc != 0) {
						break
					}
					if jt(jb((l_index2 < ji((jr_alen(jr_aget(l_array, l_index)) - 1))))) {
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50ad1c011bfe, ", "))
						if (jexc != 0) {
							break
						}
					}
				}
			}
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8e97829ad5b5, "}"))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ji((jr_alen(l_array) - 1))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_32799be19345, ", \x0a"))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func IntArrayUtil__s_toString_1__pA(p_array int64) int64 {
	IntArrayUtil__clinit()
	var l_array int64 = p_array
	_ = l_array
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N66973 bool = true
		_ = jfirst_N66973
		for {
			if (!jfirst_N66973) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66973 = false
			if (!jt(jb((l_index < jr_alen(l_array))))) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8cc2730ce597, "{"))
			if (jexc != 0) {
				break
			}
			{
				var l_index2 int64 = 0
				_ = l_index2
				var jfirst_N67008 bool = true
				_ = jfirst_N67008
				for {
					if (!jfirst_N67008) {
						l_index2 = ji((l_index2 + 1))
					}
					jfirst_N67008 = false
					if (!jt(jb((l_index2 < jr_alen(jr_aget(l_array, l_index)))))) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8cc2730ce597, "{"))
					if (jexc != 0) {
						break
					}
					{
						var l_index3 int64 = 0
						_ = l_index3
						var jfirst_N67043 bool = true
						_ = jfirst_N67043
						for {
							if (!jfirst_N67043) {
								l_index3 = ji((l_index3 + 1))
							}
							jfirst_N67043 = false
							if (!jt(jb((l_index3 < jr_alen(jr_aget(jr_aget(l_array, l_index), l_index2)))))) {
								break
							}
							jm_appendint_1__hU(l_stringBuffer, ji(jr_aget(jr_aget(jr_aget(l_array, l_index), l_index2), l_index3)))
							if (jexc != 0) {
								break
							}
							if jt(jb((l_index3 < ji((jr_alen(jr_aget(jr_aget(l_array, l_index), l_index2)) - 1))))) {
								jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50ad1c011bfe, ", "))
								if (jexc != 0) {
									break
								}
							}
						}
					}
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8e97829ad5b5, "}"))
					if (jexc != 0) {
						break
					}
					if jt(jb((l_index2 < ji((jr_alen(jr_aget(l_array, l_index)) - 1))))) {
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50ad1c011bfe, ", "))
						if (jexc != 0) {
							break
						}
					}
				}
			}
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8e97829ad5b5, "}"))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ji((jr_alen(l_array) - 1))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_32799be19345, ", \x0a"))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_50ad1c011bfe int64 = 0
var jls_8cc2730ce597 int64 = 0
var jls_8e97829ad5b5 int64 = 0
var jls_32799be19345 int64 = 0

