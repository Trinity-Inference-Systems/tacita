// System audio capture on macOS through ScreenCaptureKit (macOS 13+).
// ScreenCaptureKit always captures a display; the video is kept to a
// 2×2 frame a second and ignored.

#import <CoreGraphics/CoreGraphics.h>
#import <CoreMedia/CoreMedia.h>
#import <Foundation/Foundation.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#include <stdlib.h>
#include <string.h>

extern void dictatrSystemAudioData(uintptr_t handle, float *samples, int frames);
extern void dictatrSystemAudioStopped(uintptr_t handle);

static const double kTargetRate = 16000;

API_AVAILABLE(macos(13.0))
@interface DictatrSystemAudio : NSObject <SCStreamOutput, SCStreamDelegate>
@property(nonatomic) uintptr_t handle;
@property(nonatomic, strong) dispatch_queue_t queue;
@property(nonatomic, strong) SCStream *stream;
- (void)close;
@end

@implementation DictatrSystemAudio {
	BOOL _closed; // touched only on _queue
	float *_mono;
	float *_out;
	size_t _cap;
}

- (void)dealloc {
	free(_mono);
	free(_out);
}

- (BOOL)reserve:(size_t)frames {
	if (frames <= _cap) {
		return YES;
	}
	float *mono = realloc(_mono, frames * sizeof(float));
	if (mono == NULL) {
		return NO;
	}
	_mono = mono;
	float *out = realloc(_out, frames * sizeof(float));
	if (out == NULL) {
		return NO;
	}
	_out = out;
	_cap = frames;
	return YES;
}

- (void)stream:(SCStream *)stream didOutputSampleBuffer:(CMSampleBufferRef)buffer ofType:(SCStreamOutputType)type {
	if (_closed || type != SCStreamOutputTypeAudio || !CMSampleBufferDataIsReady(buffer)) {
		return;
	}
	const AudioStreamBasicDescription *asbd =
		CMAudioFormatDescriptionGetStreamBasicDescription(CMSampleBufferGetFormatDescription(buffer));
	if (asbd == NULL || asbd->mFormatID != kAudioFormatLinearPCM || !(asbd->mFormatFlags & kAudioFormatFlagIsFloat) ||
		asbd->mBitsPerChannel != 32 || asbd->mChannelsPerFrame == 0 || asbd->mSampleRate <= 0) {
		return;
	}
	size_t size = 0;
	if (CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(buffer, &size, NULL, 0, NULL, NULL, 0, NULL) != noErr) {
		return;
	}
	AudioBufferList *list = malloc(size);
	if (list == NULL) {
		return;
	}
	CMBlockBufferRef block = NULL;
	OSStatus status = CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(buffer, NULL, list, size, NULL, NULL,
		kCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment, &block);
	size_t frames = (size_t)CMSampleBufferGetNumSamples(buffer);
	// ScreenCaptureKit honours the requested 16 kHz; resample linearly in
	// case a system delivers another rate.
	double step = asbd->mSampleRate / kTargetRate;
	size_t outFrames = step == 1 ? frames : (size_t)((double)frames / step);
	if (status == noErr && frames > 0 && [self reserve:(frames > outFrames ? frames : outFrames)]) {
		// Downmix to mono: planar buffers hold one channel each,
		// interleaved ones all channels.
		UInt32 channels = asbd->mChannelsPerFrame;
		BOOL planar = (asbd->mFormatFlags & kAudioFormatFlagIsNonInterleaved) != 0;
		memset(_mono, 0, frames * sizeof(float));
		UInt32 used = 0;
		for (UInt32 b = 0; b < list->mNumberBuffers; b++) {
			const float *src = list->mBuffers[b].mData;
			UInt32 stride = planar ? 1 : channels;
			UInt32 inBuffer = planar ? 1 : channels;
			size_t avail = list->mBuffers[b].mDataByteSize / sizeof(float) / stride;
			size_t n = avail < frames ? avail : frames;
			for (size_t i = 0; i < n; i++) {
				for (UInt32 c = 0; c < inBuffer; c++) {
					_mono[i] += src[i * stride + c];
				}
			}
			used += inBuffer;
		}
		if (used > 1) {
			for (size_t i = 0; i < frames; i++) {
				_mono[i] /= (float)used;
			}
		}
		float *out = _mono;
		if (step != 1) {
			for (size_t i = 0; i < outFrames; i++) {
				double pos = (double)i * step;
				size_t k = (size_t)pos;
				double frac = pos - (double)k;
				float next = k + 1 < frames ? _mono[k + 1] : _mono[k];
				_out[i] = (float)((1 - frac) * _mono[k] + frac * next);
			}
			out = _out;
		}
		if (outFrames > 0) {
			dictatrSystemAudioData(_handle, out, (int)outFrames);
		}
	}
	if (block != NULL) {
		CFRelease(block);
	}
	free(list);
}

- (void)stream:(SCStream *)stream didStopWithError:(NSError *)error {
	dispatch_async(_queue, ^{
		if (!self->_closed) {
			dictatrSystemAudioStopped(self->_handle);
		}
	});
}

// close makes sure no callback reaches Go after it returns.
- (void)close {
	dispatch_sync(_queue, ^{
		self->_closed = YES;
	});
}
@end

static char *copyError(NSString *message) { return strdup(message.UTF8String); }

static NSString *const kPermissionHint =
	@"allow Screen & System Audio Recording for Dictatr in System Settings › Privacy & Security, then start the meeting again";

void *dictatr_system_audio_start(uintptr_t handle, char **err) {
	if (@available(macOS 13.0, *)) {
		if (!CGPreflightScreenCaptureAccess()) {
			CGRequestScreenCaptureAccess(); // lists Dictatr in Privacy & Security
			*err = copyError(kPermissionHint);
			return NULL;
		}
		dispatch_semaphore_t sem = dispatch_semaphore_create(0);
		__block SCShareableContent *content = nil;
		__block NSError *failure = nil;
		[SCShareableContent getShareableContentWithCompletionHandler:^(SCShareableContent *c, NSError *e) {
			content = c;
			failure = e;
			dispatch_semaphore_signal(sem);
		}];
		if (dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC)) != 0) {
			*err = copyError(@"macOS did not answer the system audio request");
			return NULL;
		}
		if (content == nil || content.displays.count == 0) {
			NSString *why = failure ? failure.localizedDescription : @"no display to capture";
			*err = copyError([NSString stringWithFormat:@"system audio unavailable: %@", why]);
			return NULL;
		}
		SCContentFilter *filter = [[SCContentFilter alloc] initWithDisplay:content.displays.firstObject
		                                                  excludingWindows:@[]];
		SCStreamConfiguration *cfg = [[SCStreamConfiguration alloc] init];
		cfg.capturesAudio = YES;
		cfg.excludesCurrentProcessAudio = YES; // not Dictatr's own cues
		cfg.sampleRate = (NSInteger)kTargetRate;
		cfg.channelCount = 1;
		cfg.width = 2;
		cfg.height = 2;
		cfg.minimumFrameInterval = CMTimeMake(1, 1);

		DictatrSystemAudio *capture = [[DictatrSystemAudio alloc] init];
		capture.handle = handle;
		capture.queue = dispatch_queue_create("dictatr.system-audio", DISPATCH_QUEUE_SERIAL);
		SCStream *stream = [[SCStream alloc] initWithFilter:filter configuration:cfg delegate:capture];
		capture.stream = stream;
		NSError *addErr = nil;
		// A screen output too, or ScreenCaptureKit logs every dropped frame.
		if (![stream addStreamOutput:capture type:SCStreamOutputTypeScreen sampleHandlerQueue:capture.queue error:&addErr] ||
			![stream addStreamOutput:capture type:SCStreamOutputTypeAudio sampleHandlerQueue:capture.queue error:&addErr]) {
			[capture close];
			*err = copyError([NSString stringWithFormat:@"system audio unavailable: %@", addErr.localizedDescription]);
			return NULL;
		}
		__block NSError *startErr = nil;
		[stream startCaptureWithCompletionHandler:^(NSError *e) {
			startErr = e;
			dispatch_semaphore_signal(sem);
		}];
		if (dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC)) != 0 || startErr != nil) {
			[capture close];
			[stream stopCaptureWithCompletionHandler:^(NSError *e) {}];
			if (startErr != nil && startErr.code == SCStreamErrorUserDeclined) {
				*err = copyError(kPermissionHint);
			} else {
				NSString *why = startErr ? startErr.localizedDescription : @"timed out";
				*err = copyError([NSString stringWithFormat:@"cannot start system audio: %@", why]);
			}
			return NULL;
		}
		return (void *)CFBridgingRetain(capture);
	}
	*err = copyError(@"system audio needs macOS 13 or later");
	return NULL;
}

void dictatr_system_audio_stop(void *ptr) {
	if (@available(macOS 13.0, *)) {
		DictatrSystemAudio *capture = CFBridgingRelease(ptr);
		[capture close];
		dispatch_semaphore_t sem = dispatch_semaphore_create(0);
		[capture.stream stopCaptureWithCompletionHandler:^(NSError *e) {
			dispatch_semaphore_signal(sem);
		}];
		dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 3 * NSEC_PER_SEC));
	}
}
