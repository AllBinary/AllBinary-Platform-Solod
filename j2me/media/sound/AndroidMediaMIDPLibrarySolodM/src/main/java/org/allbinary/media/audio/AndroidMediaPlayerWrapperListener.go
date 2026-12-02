// Generated Code Do Not Modify
// jpackage org.allbinary.media.audio
// jclass AndroidMediaPlayerWrapperListener extends Object
// jfield AndroidMediaPlayerWrapperListener logUtil commonStrings androidMediaPlayerWrapper mOnBufferingUpdateListener mOnPreparedListener mOnErrorListener mOnCompletionListener
var AndroidMediaPlayerWrapperListener__sinit int64 = 0
func AndroidMediaPlayerWrapperListener__clinit() int64 {
	if (AndroidMediaPlayerWrapperListener__sinit != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__initFields(this int64) int64 {
	AndroidMediaPlayerWrapperListener__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__uset_androidMediaPlayerWrapper(this, AndroidMediaPlayerWrapper__sget_NULL_ANDROID_MEDIA_PLAYER_WRAPPER())
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__uset_mOnBufferingUpdateListener(this, AndroidMediaPlayerOnBufferingUpdateListener__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__uset_mOnPreparedListener(this, AndroidMediaPlayerOnPreparedListener__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__uset_mOnErrorListener(this, AndroidMediaPlayerOnErrorListener__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__uset_mOnCompletionListener(this, AndroidMediaPlayerOnCompletionListener__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__init_1(this int64, p_androidMediaPlayerWrapper int64) int64 {
	var l_androidMediaPlayerWrapper int64 = p_androidMediaPlayerWrapper
	_ = l_androidMediaPlayerWrapper
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__initFields(this)
	for {
		jm_putF_3__hSOS(AndroidMediaPlayerWrapperListener__uget_logUtil(this), jgetf_START(AndroidMediaPlayerWrapperListener__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(AndroidMediaPlayerWrapperListener__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		AndroidMediaPlayerWrapperListener__uset_androidMediaPlayerWrapper(this, l_androidMediaPlayerWrapper)
		var l_mediaPlayer int64 = jm_getMediaPlayer_0(l_androidMediaPlayerWrapper)
		_ = l_mediaPlayer
		if (jexc != 0) {
			break
		}
		jm_setOnCompletionListener_1__hO(l_mediaPlayer, AndroidMediaPlayerWrapperListener__uget_mOnCompletionListener(this))
		if (jexc != 0) {
			break
		}
		jm_setOnBufferingUpdateListener_1__hO(l_mediaPlayer, AndroidMediaPlayerWrapperListener__uget_mOnBufferingUpdateListener(this))
		if (jexc != 0) {
			break
		}
		jm_setOnPreparedListener_1__hO(l_mediaPlayer, AndroidMediaPlayerWrapperListener__uget_mOnPreparedListener(this))
		if (jexc != 0) {
			break
		}
		jm_setOnErrorListener_1__hO(l_mediaPlayer, AndroidMediaPlayerWrapperListener__uget_mOnErrorListener(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidMediaPlayerWrapperListener__uget_logUtil(this), jgetf_EXCEPTION(AndroidMediaPlayerWrapperListener__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(AndroidMediaPlayerWrapperListener__uget_commonStrings(this)), l_e)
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
func AndroidMediaPlayerWrapperListener__new_1(p_androidMediaPlayerWrapper int64) int64 {
	AndroidMediaPlayerWrapperListener__clinit()
	var this int64 = jnew(jcid_AndroidMediaPlayerWrapperListener, jsize_AndroidMediaPlayerWrapperListener)
	_ = this
	AndroidMediaPlayerWrapperListener__init_1(this, p_androidMediaPlayerWrapper)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
// jclass MediaPlayerOnBufferingUpdateListener extends Object implements OnBufferingUpdateListener
// jfield MediaPlayerOnBufferingUpdateListener jouter
// jouter MediaPlayerOnBufferingUpdateListener AndroidMediaPlayerWrapperListener
var MediaPlayerOnBufferingUpdateListener__sinit int64 = 0
func MediaPlayerOnBufferingUpdateListener__clinit() int64 {
	if (MediaPlayerOnBufferingUpdateListener__sinit != 0) {
		return 0
	}
	MediaPlayerOnBufferingUpdateListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MediaPlayerOnBufferingUpdateListener__initFields(this int64) int64 {
	return 0
	return 0
}
func MediaPlayerOnBufferingUpdateListener__init_1(this int64, p_jouter int64) int64 {
	MediaPlayerOnBufferingUpdateListener__uset_jouter(this, p_jouter)
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MediaPlayerOnBufferingUpdateListener__initFields(this)
	return 0
}
func MediaPlayerOnBufferingUpdateListener__new_1(p_jouter int64) int64 {
	MediaPlayerOnBufferingUpdateListener__clinit()
	var this int64 = jnew(jcid_MediaPlayerOnBufferingUpdateListener, jsize_MediaPlayerOnBufferingUpdateListener)
	_ = this
	MediaPlayerOnBufferingUpdateListener__init_1(this, p_jouter)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onBufferingUpdate_2__pOI(this int64, p_mediaPlayer int64, p_i int64) int64 {
	var l_mediaPlayer int64 = p_mediaPlayer
	_ = l_mediaPlayer
	var l_i int64 = p_i
	_ = l_i
	return 0
	return 0
}
// jclass MediaPlayerOnPreparedListener extends Object implements OnPreparedListener
// jfield MediaPlayerOnPreparedListener jouter
// jouter MediaPlayerOnPreparedListener AndroidMediaPlayerWrapperListener
var MediaPlayerOnPreparedListener__sinit int64 = 0
func MediaPlayerOnPreparedListener__clinit() int64 {
	if (MediaPlayerOnPreparedListener__sinit != 0) {
		return 0
	}
	MediaPlayerOnPreparedListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MediaPlayerOnPreparedListener__initFields(this int64) int64 {
	return 0
	return 0
}
func MediaPlayerOnPreparedListener__init_1(this int64, p_jouter int64) int64 {
	MediaPlayerOnPreparedListener__uset_jouter(this, p_jouter)
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MediaPlayerOnPreparedListener__initFields(this)
	return 0
}
func MediaPlayerOnPreparedListener__new_1(p_jouter int64) int64 {
	MediaPlayerOnPreparedListener__clinit()
	var this int64 = jnew(jcid_MediaPlayerOnPreparedListener, jsize_MediaPlayerOnPreparedListener)
	_ = this
	MediaPlayerOnPreparedListener__init_1(this, p_jouter)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onPrepared_1__pO(this int64, p_mp int64) int64 {
	var l_mp int64 = p_mp
	_ = l_mp
	return 0
	return 0
}
// jclass MediaPlayerOnErrorListener extends Object implements OnErrorListener
// jfield MediaPlayerOnErrorListener jouter
// jouter MediaPlayerOnErrorListener AndroidMediaPlayerWrapperListener
var MediaPlayerOnErrorListener__sinit int64 = 0
func MediaPlayerOnErrorListener__clinit() int64 {
	if (MediaPlayerOnErrorListener__sinit != 0) {
		return 0
	}
	MediaPlayerOnErrorListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MediaPlayerOnErrorListener__initFields(this int64) int64 {
	return 0
	return 0
}
func MediaPlayerOnErrorListener__init_1(this int64, p_jouter int64) int64 {
	MediaPlayerOnErrorListener__uset_jouter(this, p_jouter)
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MediaPlayerOnErrorListener__initFields(this)
	return 0
}
func MediaPlayerOnErrorListener__new_1(p_jouter int64) int64 {
	MediaPlayerOnErrorListener__clinit()
	var this int64 = jnew(jcid_MediaPlayerOnErrorListener, jsize_MediaPlayerOnErrorListener)
	_ = this
	MediaPlayerOnErrorListener__init_1(this, p_jouter)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onError_3__pOII(this int64, p_mp int64, p_what int64, p_extra int64) int64 {
	var l_mp int64 = p_mp
	_ = l_mp
	var l_what int64 = p_what
	_ = l_what
	var l_extra int64 = p_extra
	_ = l_extra
	return 0
	return 0
	return 0
}
// jclass MediaPlayerOnCompletionListener extends Object implements OnCompletionListener
// jfield MediaPlayerOnCompletionListener jouter
// jouter MediaPlayerOnCompletionListener AndroidMediaPlayerWrapperListener
var MediaPlayerOnCompletionListener__sinit int64 = 0
func MediaPlayerOnCompletionListener__clinit() int64 {
	if (MediaPlayerOnCompletionListener__sinit != 0) {
		return 0
	}
	MediaPlayerOnCompletionListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MediaPlayerOnCompletionListener__initFields(this int64) int64 {
	return 0
	return 0
}
func MediaPlayerOnCompletionListener__init_1(this int64, p_jouter int64) int64 {
	MediaPlayerOnCompletionListener__uset_jouter(this, p_jouter)
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MediaPlayerOnCompletionListener__initFields(this)
	return 0
}
func MediaPlayerOnCompletionListener__new_1(p_jouter int64) int64 {
	MediaPlayerOnCompletionListener__clinit()
	var this int64 = jnew(jcid_MediaPlayerOnCompletionListener, jsize_MediaPlayerOnCompletionListener)
	_ = this
	MediaPlayerOnCompletionListener__init_1(this, p_jouter)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onCompletion_1__pO(this int64, p_mp int64) int64 {
	var l_mp int64 = p_mp
	_ = l_mp
	return 0
	return 0
}
// jclass AndroidMediaPlayerOnBufferingUpdateListener extends Object
// jfield AndroidMediaPlayerOnBufferingUpdateListener jouter ON_BUFFERING_UPDATE androidMediaPlayerWrapperListener
// jouter AndroidMediaPlayerOnBufferingUpdateListener AndroidMediaPlayerWrapperListener
var AndroidMediaPlayerOnBufferingUpdateListener__sinit int64 = 0
func AndroidMediaPlayerOnBufferingUpdateListener__clinit() int64 {
	if (AndroidMediaPlayerOnBufferingUpdateListener__sinit != 0) {
		return 0
	}
	AndroidMediaPlayerOnBufferingUpdateListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AndroidMediaPlayerOnBufferingUpdateListener__initFields(this int64) int64 {
	AndroidMediaPlayerOnBufferingUpdateListener__uset_ON_BUFFERING_UPDATE(this, jr_literal(&jls_a088ab391bf6, "onBufferingUpdate()"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__init_1(this int64, p_androidMediaPlayerWrapperListener int64) int64 {
	var l_androidMediaPlayerWrapperListener int64 = p_androidMediaPlayerWrapperListener
	_ = l_androidMediaPlayerWrapperListener
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__initFields(this)
	AndroidMediaPlayerWrapperListener__uset_androidMediaPlayerWrapperListener(this, l_androidMediaPlayerWrapperListener)
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__new_1(p_androidMediaPlayerWrapperListener int64) int64 {
	AndroidMediaPlayerWrapperListener__clinit()
	var this int64 = jnew(jcid_AndroidMediaPlayerWrapperListener, jsize_AndroidMediaPlayerWrapperListener)
	_ = this
	AndroidMediaPlayerWrapperListener__init_1(this, p_androidMediaPlayerWrapperListener)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onBufferingUpdate_2__pOI(this int64, p_mediaPlayer int64, p_i int64) int64 {
	var l_mediaPlayer int64 = p_mediaPlayer
	_ = l_mediaPlayer
	var l_i int64 = p_i
	_ = l_i
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(l_logUtil, jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_ec852953b8b9, "Update buffer: ")), l_i), jr_literal(&jls_3d5e1d9c067a, "%"))), this, AndroidMediaPlayerWrapperListener__uget_ON_BUFFERING_UPDATE(this))
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hS(jgetf_androidMediaPlayerWrapper(AndroidMediaPlayerWrapperListener__uget_androidMediaPlayerWrapperListener(this)), PlayerListener__sget_DEVICE_UNAVAILABLE())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass AndroidMediaPlayerOnPreparedListener extends Object
// jfield AndroidMediaPlayerOnPreparedListener jouter ON_PREPARE androidMediaPlayerWrapperListener
// jouter AndroidMediaPlayerOnPreparedListener AndroidMediaPlayerWrapperListener
var AndroidMediaPlayerOnPreparedListener__sinit int64 = 0
func AndroidMediaPlayerOnPreparedListener__clinit() int64 {
	if (AndroidMediaPlayerOnPreparedListener__sinit != 0) {
		return 0
	}
	AndroidMediaPlayerOnPreparedListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AndroidMediaPlayerOnPreparedListener__initFields(this int64) int64 {
	AndroidMediaPlayerOnPreparedListener__uset_ON_PREPARE(this, jr_literal(&jls_78c96597b22c, "onPrepare()"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__init_1(this int64, p_androidMediaPlayerWrapperListener int64) int64 {
	var l_androidMediaPlayerWrapperListener int64 = p_androidMediaPlayerWrapperListener
	_ = l_androidMediaPlayerWrapperListener
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__initFields(this)
	AndroidMediaPlayerWrapperListener__uset_androidMediaPlayerWrapperListener(this, l_androidMediaPlayerWrapperListener)
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__new_1(p_androidMediaPlayerWrapperListener int64) int64 {
	AndroidMediaPlayerWrapperListener__clinit()
	var this int64 = jnew(jcid_AndroidMediaPlayerWrapperListener, jsize_AndroidMediaPlayerWrapperListener)
	_ = this
	AndroidMediaPlayerWrapperListener__init_1(this, p_androidMediaPlayerWrapperListener)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onPrepared_1__pO(this int64, p_mp int64) int64 {
	var l_mp int64 = p_mp
	_ = l_mp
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
	jm_putF_3__hSOS(l_logUtil, jgetf_START(l_commonStrings), this, AndroidMediaPlayerWrapperListener__uget_ON_PREPARE(this))
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hS(jgetf_androidMediaPlayerWrapper(AndroidMediaPlayerWrapperListener__uget_androidMediaPlayerWrapperListener(this)), PlayerListener__sget_DEVICE_AVAILABLE())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass AndroidMediaPlayerOnErrorListener extends Object
// jfield AndroidMediaPlayerOnErrorListener jouter ON_ERROR androidMediaPlayerWrapperListener
// jouter AndroidMediaPlayerOnErrorListener AndroidMediaPlayerWrapperListener
var AndroidMediaPlayerOnErrorListener__sinit int64 = 0
func AndroidMediaPlayerOnErrorListener__clinit() int64 {
	if (AndroidMediaPlayerOnErrorListener__sinit != 0) {
		return 0
	}
	AndroidMediaPlayerOnErrorListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AndroidMediaPlayerOnErrorListener__initFields(this int64) int64 {
	AndroidMediaPlayerOnErrorListener__uset_ON_ERROR(this, jr_literal(&jls_58c7c7a65905, "onError()"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__init_1(this int64, p_androidMediaPlayerWrapperListener int64) int64 {
	var l_androidMediaPlayerWrapperListener int64 = p_androidMediaPlayerWrapperListener
	_ = l_androidMediaPlayerWrapperListener
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__initFields(this)
	AndroidMediaPlayerWrapperListener__uset_androidMediaPlayerWrapperListener(this, l_androidMediaPlayerWrapperListener)
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__new_1(p_androidMediaPlayerWrapperListener int64) int64 {
	AndroidMediaPlayerWrapperListener__clinit()
	var this int64 = jnew(jcid_AndroidMediaPlayerWrapperListener, jsize_AndroidMediaPlayerWrapperListener)
	_ = this
	AndroidMediaPlayerWrapperListener__init_1(this, p_androidMediaPlayerWrapperListener)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onError_3__pOII(this int64, p_mp int64, p_what int64, p_extra int64) int64 {
	var l_mp int64 = p_mp
	_ = l_mp
	var l_what int64 = p_what
	_ = l_what
	var l_extra int64 = p_extra
	_ = l_extra
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(l_logUtil, jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jr_literal(&jls_7076f4ddbeae, "What: ")), l_what), jr_literal(&jls_a04614f40d8d, " Extra: ")), l_extra)), this, AndroidMediaPlayerWrapperListener__uget_ON_ERROR(this))
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hS(jgetf_androidMediaPlayerWrapper(AndroidMediaPlayerWrapperListener__uget_androidMediaPlayerWrapperListener(this)), PlayerListener__sget_ERROR())
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
// jclass AndroidMediaPlayerOnCompletionListener extends Object
// jfield AndroidMediaPlayerOnCompletionListener jouter ON_COMPLETE androidMediaPlayerWrapperListener
// jouter AndroidMediaPlayerOnCompletionListener AndroidMediaPlayerWrapperListener
var AndroidMediaPlayerOnCompletionListener__sinit int64 = 0
func AndroidMediaPlayerOnCompletionListener__clinit() int64 {
	if (AndroidMediaPlayerOnCompletionListener__sinit != 0) {
		return 0
	}
	AndroidMediaPlayerOnCompletionListener__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AndroidMediaPlayerOnCompletionListener__initFields(this int64) int64 {
	AndroidMediaPlayerOnCompletionListener__uset_ON_COMPLETE(this, jr_literal(&jls_3bb9fa7d90a3, "onComplete()"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__init_1(this int64, p_androidMediaPlayerWrapperListener int64) int64 {
	var l_androidMediaPlayerWrapperListener int64 = p_androidMediaPlayerWrapperListener
	_ = l_androidMediaPlayerWrapperListener
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapperListener__initFields(this)
	AndroidMediaPlayerWrapperListener__uset_androidMediaPlayerWrapperListener(this, l_androidMediaPlayerWrapperListener)
	return 0
	return 0
}
func AndroidMediaPlayerWrapperListener__new_1(p_androidMediaPlayerWrapperListener int64) int64 {
	AndroidMediaPlayerWrapperListener__clinit()
	var this int64 = jnew(jcid_AndroidMediaPlayerWrapperListener, jsize_AndroidMediaPlayerWrapperListener)
	_ = this
	AndroidMediaPlayerWrapperListener__init_1(this, p_androidMediaPlayerWrapperListener)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapperListener__m_onCompletion_1__pO(this int64, p_mp int64) int64 {
	var l_mp int64 = p_mp
	_ = l_mp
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
	jm_putF_3__hSOS(l_logUtil, jgetf_START(l_commonStrings), this, AndroidMediaPlayerWrapperListener__uget_ON_COMPLETE(this))
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hS(jgetf_androidMediaPlayerWrapper(AndroidMediaPlayerWrapperListener__uget_androidMediaPlayerWrapperListener(this)), PlayerListener__sget_END_OF_MEDIA())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_a088ab391bf6 int64 = 0
var jls_ec852953b8b9 int64 = 0
var jls_3d5e1d9c067a int64 = 0
var jls_78c96597b22c int64 = 0
var jls_58c7c7a65905 int64 = 0
var jls_7076f4ddbeae int64 = 0
var jls_a04614f40d8d int64 = 0
var jls_3bb9fa7d90a3 int64 = 0

