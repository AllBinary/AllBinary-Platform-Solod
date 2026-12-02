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
// jpackage org.allbinary.logic.system.security.crypt.jcehelper
// jclass AbBasicCrypt extends Object implements CryptInterface
// jfield AbBasicCrypt cipher secretKey algorithm key
var AbBasicCrypt__sinit int64 = 0
func AbBasicCrypt__clinit() int64 {
	if (AbBasicCrypt__sinit != 0) {
		return 0
	}
	AbBasicCrypt__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AbBasicCrypt__initFields(this int64) int64 {
	return 0
	return 0
}
func AbBasicCrypt__init_2(this int64, p_algorithm int64, p_key int64) int64 {
	var l_algorithm int64 = p_algorithm
	_ = l_algorithm
	var l_key int64 = p_key
	_ = l_key
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbBasicCrypt__initFields(this)
	for {
		AbBasicCrypt__uset_algorithm(this, l_algorithm)
		AbBasicCrypt__uset_key(this, jm_getBytes_0(l_key))
		if (jexc != 0) {
			break
		}
		jm_init_0(this)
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
		PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_70e5c37615ba, "AbCrypt(alg,key)"), l_e)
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
func AbBasicCrypt__new_2(p_algorithm int64, p_key int64) int64 {
	AbBasicCrypt__clinit()
	var this int64 = jnew(jcid_AbBasicCrypt, jsize_AbBasicCrypt)
	_ = this
	AbBasicCrypt__init_2(this, p_algorithm, p_key)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbBasicCrypt__m_init_0(this int64) int64 {
	for {
		var l_sunJce int64 = SunJCE__new_0()
		_ = l_sunJce
		if (jexc != 0) {
			break
		}
		Security__s_addProvider_1__hO(l_sunJce)
		if (jexc != 0) {
			break
		}
		var l_keySpec int64 = jm_getInstance_2__hSA(KeySpecFactory__s_getInstance_0(), AbBasicCrypt__uget_algorithm(this), AbBasicCrypt__uget_key(this))
		_ = l_keySpec
		if (jexc != 0) {
			break
		}
		var l_keyFactory int64 = SecretKeyFactory__s_getInstance_1__hS(AbBasicCrypt__uget_algorithm(this))
		_ = l_keyFactory
		if (jexc != 0) {
			break
		}
		AbBasicCrypt__uset_secretKey(this, jm_generateSecret_1__hO(l_keyFactory, l_keySpec))
		if (jexc != 0) {
			break
		}
		AbBasicCrypt__uset_cipher(this, Cipher__s_getInstance_1__hS(AbBasicCrypt__uget_algorithm(this)))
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
		PreLogUtil__s_putOE_4__hSOSU(jr_literal(&jls_571cb1b544a9, "init Failed"), this, jgetf_INIT(l_commonStrings), l_e)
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
func AbBasicCrypt__m_encrypt_1__pA(this int64, p_array int64) int64 {
	var l_array int64 = p_array
	_ = l_array
	for {
		jm_init_2__hUO(AbBasicCrypt__uget_cipher(this), Cipher__sget_ENCRYPT_MODE(), AbBasicCrypt__uget_secretKey(this))
		if (jexc != 0) {
			break
		}
		var l_ivArray int64 = jm_getEncoded_0(AbBasicCrypt__uget_secretKey(this))
		_ = l_ivArray
		if (jexc != 0) {
			break
		}
		var l_encrypted int64 = jm_doFinal_1__hA(AbBasicCrypt__uget_cipher(this), l_array)
		_ = l_encrypted
		if (jexc != 0) {
			break
		}
		var l_result int64 = jr_newArray(ji((jr_alen(l_ivArray) + jr_alen(l_encrypted))))
		_ = l_result
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_4612f68f8d8d, "ivArray Length: "), jr_strOfLong(jr_alen(l_ivArray))), this, jr_literal(&jls_7e21a073c084, "encrypt"))
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N67833 bool = true
			_ = jfirst_N67833
			for {
				if (!jfirst_N67833) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67833 = false
				if (!jt(jb((l_index < jr_alen(l_ivArray))))) {
					break
				}
				jr_aset(l_result, l_index, jr_aget(l_ivArray, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N67968 bool = true
			_ = jfirst_N67968
			for {
				if (!jfirst_N67968) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67968 = false
				if (!jt(jb((l_index < jr_alen(l_encrypted))))) {
					break
				}
				jr_aset(l_result, ji((l_index + jr_alen(l_ivArray))), jr_aget(l_encrypted, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		PreLogUtil__s_putOE_4__hSOSU(jr_literal(&jls_23522222db1b, "Encrypt Failed"), this, jr_literal(&jls_7e21a073c084, "encrypt"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbBasicCrypt__m_decrypt_1__pA(this int64, p_array int64) int64 {
	var l_array int64 = p_array
	_ = l_array
	for {
		jm_init_2__hUO(AbBasicCrypt__uget_cipher(this), Cipher__sget_DECRYPT_MODE(), AbBasicCrypt__uget_secretKey(this))
		if (jexc != 0) {
			break
		}
		var l_ivArray int64 = jr_newArray(8)
		_ = l_ivArray
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N68380 bool = true
			_ = jfirst_N68380
			for {
				if (!jfirst_N68380) {
					l_index = ji((l_index + 1))
				}
				jfirst_N68380 = false
				if (!jt(jb((l_index < 8)))) {
					break
				}
				jr_aset(l_ivArray, l_index, jr_aget(l_array, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_4612f68f8d8d, "ivArray Length: "), jr_strOfLong(jr_alen(l_ivArray))), this, jr_literal(&jls_7e21a073c084, "encrypt"))
		if (jexc != 0) {
			break
		}
		var l_result int64 = jr_newArray(ji((jr_alen(l_array) - jr_alen(l_ivArray))))
		_ = l_result
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = jr_alen(l_ivArray)
			_ = l_index
			var jfirst_N68642 bool = true
			_ = jfirst_N68642
			for {
				if (!jfirst_N68642) {
					l_index = ji((l_index + 1))
				}
				jfirst_N68642 = false
				if (!jt(jb((l_index < jr_alen(l_array))))) {
					break
				}
				jr_aset(l_result, ji((l_index - jr_alen(l_ivArray))), jr_aget(l_array, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_decrypted int64 = jm_doFinal_1__hA(AbBasicCrypt__uget_cipher(this), l_result)
		_ = l_decrypted
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		PreLogUtil__s_putOE_4__hSOSU(jr_literal(&jls_3f213decbbc0, "decrypt Failed"), this, jr_literal(&jls_1f753c1abf7d, "decrypt"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_70e5c37615ba int64 = 0
var jls_571cb1b544a9 int64 = 0
var jls_4612f68f8d8d int64 = 0
var jls_7e21a073c084 int64 = 0
var jls_23522222db1b int64 = 0
var jls_3f213decbbc0 int64 = 0
var jls_1f753c1abf7d int64 = 0

