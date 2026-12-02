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
// jpackage org.allbinary.logic.string.regex.replace
// jclass Replace extends Object
// jfield Replace logUtil j2seUtil REPLACERS_ ALL FOUND_KEY hashMap
var Replace__sinit int64 = 0
func Replace__clinit() int64 {
	if (Replace__sinit != 0) {
		return 0
	}
	Replace__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Replace__initFields(this int64) int64 {
	Replace__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Replace__uset_j2seUtil(this, J2SEUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Replace__uset_REPLACERS_(this, jr_literal(&jls_5deaf54a3b86, "Replacers: "))
	if (jexc != 0) {
		return 0
	}
	Replace__uset_ALL(this, jr_literal(&jls_cc42010ec8e7, "all"))
	if (jexc != 0) {
		return 0
	}
	Replace__uset_FOUND_KEY(this, jr_literal(&jls_315ace82ebcf, "found key total: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Replace__init_2(this int64, p_key int64, p_value int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Replace__initFields(this)
	Replace__uset_hashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(Replace__uget_hashMap(this), jr_aput(jr_newArray(1), 0, l_key), jr_aput(jr_newArray(1), 0, l_value))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Replace__new_2(p_key int64, p_value int64) int64 {
	Replace__clinit()
	var this int64 = jnew(jcid_Replace, jsize_Replace)
	_ = this
	Replace__init_2(this, p_key, p_value)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Replace__init_b_2(this int64, p_keys int64, p_values int64) int64 {
	var l_keys int64 = p_keys
	_ = l_keys
	var l_values int64 = p_values
	_ = l_values
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Replace__initFields(this)
	Replace__uset_hashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hAA(Replace__uget_hashMap(this), l_keys, l_values)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Replace__new_b_2(p_keys int64, p_values int64) int64 {
	Replace__clinit()
	var this int64 = jnew(jcid_Replace, jsize_Replace)
	_ = this
	Replace__init_b_2(this, p_keys, p_values)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Replace__init_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Replace__initFields(this)
	Replace__uset_hashMap(this, l_hashMap)
	return 0
	return 0
}
func Replace__new_1(p_hashMap int64) int64 {
	Replace__clinit()
	var this int64 = jnew(jcid_Replace, jsize_Replace)
	_ = this
	Replace__init_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Replace__m_all_1__pS(this int64, p_replace int64) int64 {
	var l_replace int64 = p_replace
	_ = l_replace
	return jm_upTo_2__hSI(this, l_replace, Integer__sget_MIN_VALUE())
	return 0
	return 0
}
func Replace__m_upTo_2__pSI(this int64, p_replace int64, p_total int64) int64 {
	var l_replace int64 = p_replace
	_ = l_replace
	var l_total int64 = p_total
	_ = l_total
	var l_newStringBuffer int64 = StringMaker__new_0()
	_ = l_newStringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_totalNumberOfReplaces int64 = 0
	_ = l_totalNumberOfReplaces
	var l_keys int64 = 0
	_ = l_keys
	var l_values int64 = 0
	_ = l_values
	var l_keyArray int64 = jm_getHashMapAsArray_1__hO(Replace__uget_j2seUtil(this), Replace__uget_hashMap(this))
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	{
		var l_index2 int64 = 0
		_ = l_index2
		var jfirst_N70836 bool = true
		_ = jfirst_N70836
		for {
			if (!jfirst_N70836) {
				l_index2 = ji((l_index2 + 1))
			}
			jfirst_N70836 = false
			if (!jt(jb((l_index2 < l_size)))) {
				break
			}
			l_keys = jr_aget(l_keyArray, l_index2)
			if (jexc != 0) {
				break
			}
			l_values = jm_get_1__hA(Replace__uget_hashMap(this), l_keys)
			if (jexc != 0) {
				break
			}
			var l_foundTotal int64 = 0
			_ = l_foundTotal
			var l_index int64 = 0
			_ = l_index
			var l_nextKey int64 = 0
			_ = l_nextKey
			var l_end int64 = 0
			_ = l_end
			var l_nextSecondKey int64 = 0
			_ = l_nextSecondKey
			var l_begin2 int64 = 0
			_ = l_begin2
			for jt(jb((l_index < jm_length_0(l_replace)))) {
				var l_begin int64 = jm_indexOf_2__hSI(l_replace, jr_aget(l_keys, 0), l_index)
				_ = l_begin
				if (jexc != 0) {
					break
				}
				if jt(jb((l_begin != ((-1))))) {
					l_foundTotal = jladd(l_foundTotal, 1)
					if jt(jb((jlrem(l_foundTotal, 100) == 0))) {
						jr_println(jr_concat(Replace__uget_FOUND_KEY(this), jr_strOfLong(l_foundTotal)))
						if (jexc != 0) {
							break
						}
					}
					l_nextKey = jr_aget(l_keys, 0)
					if (jexc != 0) {
						break
					}
					l_end = ji((l_begin + jm_length_0(l_nextKey)))
					if (jexc != 0) {
						break
					}
					jm_delete_2__hII(l_newStringBuffer, 0, jm_length_0(l_newStringBuffer))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_newStringBuffer, jm_substring_2__hII(l_replace, 0, l_begin))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_newStringBuffer, jr_aget(l_values, 0))
					if (jexc != 0) {
						break
					}
					l_index = jm_length_0(l_newStringBuffer)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_newStringBuffer, jm_substring_2__hII(l_replace, l_end, jm_length_0(l_replace)))
					if (jexc != 0) {
						break
					}
					l_replace = jm_toString_0(l_newStringBuffer)
					if (jexc != 0) {
						break
					}
					if jt(jb((jr_alen(l_keys) > 1))) {
						l_nextSecondKey = jr_aget(l_keys, 1)
						if (jexc != 0) {
							break
						}
						l_begin2 = jm_indexOf_2__hSI(l_replace, l_nextSecondKey, l_index)
						if (jexc != 0) {
							break
						}
						if jt(jb((l_begin2 != ((-1))))) {
							var l_end2 int64 = ji((l_begin2 + jm_length_0(l_nextSecondKey)))
							_ = l_end2
							if (jexc != 0) {
								break
							}
							jm_delete_2__hII(l_newStringBuffer, 0, jm_length_0(l_newStringBuffer))
							if (jexc != 0) {
								break
							}
							jm_append_1__hS(l_newStringBuffer, jm_substring_2__hII(l_replace, 0, l_begin2))
							if (jexc != 0) {
								break
							}
							jm_append_1__hS(l_newStringBuffer, jr_aget(l_values, 1))
							if (jexc != 0) {
								break
							}
							l_index = jm_length_0(l_newStringBuffer)
							if (jexc != 0) {
								break
							}
							jm_append_1__hS(l_newStringBuffer, jm_substring_2__hII(l_replace, l_end2, jm_length_0(l_replace)))
							if (jexc != 0) {
								break
							}
							l_replace = jm_toString_0(l_newStringBuffer)
							if (jexc != 0) {
								break
							}
						}
					}
					l_totalNumberOfReplaces = ji((l_totalNumberOfReplaces + 1))
					if jt(jb((jt(jb((l_total != Integer__sget_MIN_VALUE()))) && jt(jb((l_totalNumberOfReplaces >= l_total)))))) {
						break
					}
				} else {
					break
				}
			}
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_totalNumberOfReplaces > 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_REPLACE(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(Replace__uget_logUtil(this), jr_concat(jr_literal(&jls_07e915385e3d, "Total Number Of Replaces: "), jr_strOfLong(l_totalNumberOfReplaces)), this, Replace__uget_ALL(this))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return l_replace
	return 0
	return 0
}
func Replace__m_line_1__pS(this int64, p_replace int64) int64 {
	var l_replace int64 = p_replace
	_ = l_replace
	var l_newStringBuffer int64 = StringMaker__new_0()
	_ = l_newStringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_totalNumberOfReplaces int64 = 0
	_ = l_totalNumberOfReplaces
	var l_key int64 = 0
	_ = l_key
	var l_value int64 = 0
	_ = l_value
	var l_keyArray int64 = jm_getHashMapAsArray_1__hO(Replace__uget_j2seUtil(this), Replace__uget_hashMap(this))
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	{
		var l_index2 int64 = 0
		_ = l_index2
		var jfirst_N72844 bool = true
		_ = jfirst_N72844
		for {
			if (!jfirst_N72844) {
				l_index2 = ji((l_index2 + 1))
			}
			jfirst_N72844 = false
			if (!jt(jb((l_index2 < l_size)))) {
				break
			}
			l_key = jr_aget(l_keyArray, l_index2)
			if (jexc != 0) {
				break
			}
			l_value = jm_get_1__hS(Replace__uget_hashMap(this), l_key)
			if (jexc != 0) {
				break
			}
			var l_index int64 = 0
			_ = l_index
			for jt(jb((l_index < jm_length_0(l_replace)))) {
				jm_delete_2__hII(l_newStringBuffer, 0, jm_length_0(l_newStringBuffer))
				if (jexc != 0) {
					break
				}
				var l_begin int64 = jm_indexOf_2__hSI(l_replace, l_key, l_index)
				_ = l_begin
				if (jexc != 0) {
					break
				}
				if jt(jb((l_begin != ((-1))))) {
					jr_println(Replace__uget_FOUND_KEY(this))
					if (jexc != 0) {
						break
					}
					var l_end int64 = ji((String__m_indexOfChar_2(l_replace, 10, ji((l_begin + jm_length_0(l_key)))) + 1))
					_ = l_end
					if (jexc != 0) {
						break
					}
					if jt(jb((l_end >= 0))) {
						jm_append_1__hS(l_newStringBuffer, jm_substring_2__hII(l_replace, 0, l_begin))
						if (jexc != 0) {
							break
						}
						l_index = jm_length_0(l_newStringBuffer)
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_newStringBuffer, jm_substring_2__hII(l_replace, l_end, jm_length_0(l_replace)))
						if (jexc != 0) {
							break
						}
						l_replace = jm_toString_0(l_newStringBuffer)
						if (jexc != 0) {
							break
						}
						l_totalNumberOfReplaces = ji((l_totalNumberOfReplaces + 1))
					}
				} else {
					break
				}
			}
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_REPLACE(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(Replace__uget_logUtil(this), jr_concat(jr_literal(&jls_07e915385e3d, "Total Number Of Replaces: "), jr_strOfLong(l_totalNumberOfReplaces)), this, Replace__uget_ALL(this))
		if (jexc != 0) {
			return 0
		}
	}
	return l_replace
	return 0
	return 0
}
func Replace__s_main_1__pA(p_args int64) int64 {
	Replace__clinit()
	var l_args int64 = p_args
	_ = l_args
	for {
		var l_stringUtil int64 = StringUtil__s_getInstance_0()
		_ = l_stringUtil
		if (jexc != 0) {
			break
		}
		var l_appUrlGlobals int64 = AppUrlGlobals__new_0()
		_ = l_appUrlGlobals
		if (jexc != 0) {
			break
		}
		jm_setWebappPath_1__hS(l_appUrlGlobals, jr_literal(&jls_316fa4847e19, "G:/mnt/bc/mydev/work/allbinary_src/ToolsJavaLibrary/tools"))
		if (jexc != 0) {
			break
		}
		URLGLOBALS__s_init_1__hO(l_appUrlGlobals)
		if (jexc != 0) {
			break
		}
		var l_testString int64 = jr_literal(&jls_a4a14adc2c50, "\"super gun\" big tank \"goodgunriflegun")
		_ = l_testString
		var l_replace int64 = Replace__new_2(jr_literal(&jls_a59b0133c8c3, "gun"), jr_literal(&jls_a14ed7355b47, "abcdefghijklmnopqrstuxwxyzabcdefghijklmnopqrstuxwxyz"))
		_ = l_replace
		if (jexc != 0) {
			break
		}
		jr_println(jr_concat(jr_literal(&jls_72c062b1d55e, "Old String: "), l_testString))
		if (jexc != 0) {
			break
		}
		l_testString = jm_all_1__hS(l_replace, l_testString)
		if (jexc != 0) {
			break
		}
		jr_println(jr_concat(jr_literal(&jls_80beb2d931bb, "New String: "), l_testString))
		if (jexc != 0) {
			break
		}
		var l_replaceCat int64 = Replace__new_2(jr_literal(&jls_a14ed7355b47, "abcdefghijklmnopqrstuxwxyzabcdefghijklmnopqrstuxwxyz"), jgetf_EMPTY_STRING(l_stringUtil))
		_ = l_replaceCat
		if (jexc != 0) {
			break
		}
		l_testString = jm_all_1__hS(l_replaceCat, l_testString)
		if (jexc != 0) {
			break
		}
		jr_println(jr_concat(jr_literal(&jls_80beb2d931bb, "New String: "), l_testString))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_5deaf54a3b86 int64 = 0
var jls_cc42010ec8e7 int64 = 0
var jls_315ace82ebcf int64 = 0
var jls_07e915385e3d int64 = 0
var jls_316fa4847e19 int64 = 0
var jls_a4a14adc2c50 int64 = 0
var jls_a59b0133c8c3 int64 = 0
var jls_a14ed7355b47 int64 = 0
var jls_72c062b1d55e int64 = 0
var jls_80beb2d931bb int64 = 0

