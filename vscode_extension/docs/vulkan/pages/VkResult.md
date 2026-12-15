[**VkResult**](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) — Vulkan command return codes

While the core Vulkan API is not designed to capture incorrect usage, some circumstances still require return codes. Commands in Vulkan return their status via return codes that are in one of two categories:

- Successful completion codes are returned when a command needs to communicate success or status information. All successful completion codes are non-negative values.
- Runtime error codes are returned when a command needs to communicate a failure that could only be detected at runtime. All runtime error codes are negative values.

All return codes in Vulkan are reported via [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) return values. The possible codes are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkResult {
    VK_SUCCESS = 0,
    VK_NOT_READY = 1,
    VK_TIMEOUT = 2,
    VK_EVENT_SET = 3,
    VK_EVENT_RESET = 4,
    VK_INCOMPLETE = 5,
    VK_ERROR_OUT_OF_HOST_MEMORY = -1,
    VK_ERROR_OUT_OF_DEVICE_MEMORY = -2,
    VK_ERROR_INITIALIZATION_FAILED = -3,
    VK_ERROR_DEVICE_LOST = -4,
    VK_ERROR_MEMORY_MAP_FAILED = -5,
    VK_ERROR_LAYER_NOT_PRESENT = -6,
    VK_ERROR_EXTENSION_NOT_PRESENT = -7,
    VK_ERROR_FEATURE_NOT_PRESENT = -8,
    VK_ERROR_INCOMPATIBLE_DRIVER = -9,
    VK_ERROR_TOO_MANY_OBJECTS = -10,
    VK_ERROR_FORMAT_NOT_SUPPORTED = -11,
    VK_ERROR_FRAGMENTED_POOL = -12,
    VK_ERROR_UNKNOWN = -13,
  // Provided by VK_VERSION_1_0
    VK_ERROR_VALIDATION_FAILED = -1000011001,
  // Provided by VK_VERSION_1_1
    VK_ERROR_OUT_OF_POOL_MEMORY = -1000069000,
  // Provided by VK_VERSION_1_1
    VK_ERROR_INVALID_EXTERNAL_HANDLE = -1000072003,
  // Provided by VK_VERSION_1_2
    VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS = -1000257000,
  // Provided by VK_VERSION_1_2
    VK_ERROR_FRAGMENTATION = -1000161000,
  // Provided by VK_VERSION_1_3
    VK_PIPELINE_COMPILE_REQUIRED = 1000297000,
  // Provided by VK_VERSION_1_4
    VK_ERROR_NOT_PERMITTED = -1000174001,
  // Provided by VK_KHR_surface
    VK_ERROR_SURFACE_LOST_KHR = -1000000000,
  // Provided by VK_KHR_surface
    VK_ERROR_NATIVE_WINDOW_IN_USE_KHR = -1000000001,
  // Provided by VK_KHR_swapchain
    VK_SUBOPTIMAL_KHR = 1000001003,
  // Provided by VK_KHR_swapchain
    VK_ERROR_OUT_OF_DATE_KHR = -1000001004,
  // Provided by VK_KHR_display_swapchain
    VK_ERROR_INCOMPATIBLE_DISPLAY_KHR = -1000003001,
  // Provided by VK_NV_glsl_shader
    VK_ERROR_INVALID_SHADER_NV = -1000012000,
  // Provided by VK_KHR_video_queue
    VK_ERROR_IMAGE_USAGE_NOT_SUPPORTED_KHR = -1000023000,
  // Provided by VK_KHR_video_queue
    VK_ERROR_VIDEO_PICTURE_LAYOUT_NOT_SUPPORTED_KHR = -1000023001,
  // Provided by VK_KHR_video_queue
    VK_ERROR_VIDEO_PROFILE_OPERATION_NOT_SUPPORTED_KHR = -1000023002,
  // Provided by VK_KHR_video_queue
    VK_ERROR_VIDEO_PROFILE_FORMAT_NOT_SUPPORTED_KHR = -1000023003,
  // Provided by VK_KHR_video_queue
    VK_ERROR_VIDEO_PROFILE_CODEC_NOT_SUPPORTED_KHR = -1000023004,
  // Provided by VK_KHR_video_queue
    VK_ERROR_VIDEO_STD_VERSION_NOT_SUPPORTED_KHR = -1000023005,
  // Provided by VK_EXT_image_drm_format_modifier
    VK_ERROR_INVALID_DRM_FORMAT_MODIFIER_PLANE_LAYOUT_EXT = -1000158000,
  // Provided by VK_EXT_present_timing
    VK_ERROR_PRESENT_TIMING_QUEUE_FULL_EXT = -1000208000,
  // Provided by VK_EXT_full_screen_exclusive
    VK_ERROR_FULL_SCREEN_EXCLUSIVE_MODE_LOST_EXT = -1000255000,
  // Provided by VK_KHR_deferred_host_operations
    VK_THREAD_IDLE_KHR = 1000268000,
  // Provided by VK_KHR_deferred_host_operations
    VK_THREAD_DONE_KHR = 1000268001,
  // Provided by VK_KHR_deferred_host_operations
    VK_OPERATION_DEFERRED_KHR = 1000268002,
  // Provided by VK_KHR_deferred_host_operations
    VK_OPERATION_NOT_DEFERRED_KHR = 1000268003,
  // Provided by VK_KHR_video_encode_queue
    VK_ERROR_INVALID_VIDEO_STD_PARAMETERS_KHR = -1000299000,
  // Provided by VK_EXT_image_compression_control
    VK_ERROR_COMPRESSION_EXHAUSTED_EXT = -1000338000,
  // Provided by VK_NV_application_driver_state
    VK_ERROR_INCOMPATIBLE_APPLICATION_DRIVER_STATE_NV = -1000432000,
  // Provided by VK_EXT_shader_object
    VK_INCOMPATIBLE_SHADER_BINARY_EXT = 1000482000,
  // Provided by VK_KHR_pipeline_binary
    VK_PIPELINE_BINARY_MISSING_KHR = 1000483000,
  // Provided by VK_KHR_pipeline_binary
    VK_ERROR_NOT_ENOUGH_SPACE_KHR = -1000483000,
  // Provided by VK_EXT_debug_report
    VK_ERROR_VALIDATION_FAILED_EXT = VK_ERROR_VALIDATION_FAILED,
  // Provided by VK_KHR_maintenance1
    VK_ERROR_OUT_OF_POOL_MEMORY_KHR = VK_ERROR_OUT_OF_POOL_MEMORY,
  // Provided by VK_KHR_external_memory
    VK_ERROR_INVALID_EXTERNAL_HANDLE_KHR = VK_ERROR_INVALID_EXTERNAL_HANDLE,
  // Provided by VK_EXT_descriptor_indexing
    VK_ERROR_FRAGMENTATION_EXT = VK_ERROR_FRAGMENTATION,
  // Provided by VK_EXT_global_priority
    VK_ERROR_NOT_PERMITTED_EXT = VK_ERROR_NOT_PERMITTED,
  // Provided by VK_KHR_global_priority
    VK_ERROR_NOT_PERMITTED_KHR = VK_ERROR_NOT_PERMITTED,
  // Provided by VK_EXT_buffer_device_address
    VK_ERROR_INVALID_DEVICE_ADDRESS_EXT = VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS,
  // Provided by VK_KHR_buffer_device_address
    VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS_KHR = VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS,
  // Provided by VK_EXT_pipeline_creation_cache_control
    VK_PIPELINE_COMPILE_REQUIRED_EXT = VK_PIPELINE_COMPILE_REQUIRED,
  // Provided by VK_EXT_pipeline_creation_cache_control
    VK_ERROR_PIPELINE_COMPILE_REQUIRED_EXT = VK_PIPELINE_COMPILE_REQUIRED,
  // Provided by VK_EXT_shader_object
  // VK_ERROR_INCOMPATIBLE_SHADER_BINARY_EXT is a legacy alias
    VK_ERROR_INCOMPATIBLE_SHADER_BINARY_EXT = VK_INCOMPATIBLE_SHADER_BINARY_EXT,
} VkResult;
```

## Description

### Success Codes

- [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) Command successfully completed
- [VK\_NOT\_READY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A fence or query has not yet completed
- [VK\_TIMEOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A wait operation has not completed in the specified time
- [VK\_EVENT\_SET](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) An event is signaled
- [VK\_EVENT\_RESET](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) An event is unsignaled
- [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A return array was too small for the result
- [VK\_SUBOPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A swapchain no longer matches the surface properties exactly, but **can** still be used to present to the surface successfully.
- [VK\_THREAD\_IDLE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A deferred operation is not complete but there is currently no work for this thread to do at the time of this call.
- [VK\_THREAD\_DONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A deferred operation is not complete but there is no work remaining to assign to additional threads.
- [VK\_OPERATION\_DEFERRED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A deferred operation was requested and at least some of the work was deferred.
- [VK\_OPERATION\_NOT\_DEFERRED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A deferred operation was requested and no operations were deferred.
- [VK\_PIPELINE\_COMPILE\_REQUIRED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A requested pipeline creation would have required compilation, but the application requested compilation to not be performed.
- [VK\_PIPELINE\_BINARY\_MISSING\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The application attempted to create a pipeline binary by querying an internal cache, but the internal cache entry did not exist.
- [VK\_INCOMPATIBLE\_SHADER\_BINARY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The provided binary shader code is not compatible with this device.

  > In the initial version of the `VK_EXT_shader_object` extension, this return code was named [VK\_ERROR\_INCOMPATIBLE\_SHADER\_BINARY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) and improperly described as an error code. The name has been changed, but the old name is retained as an alias for compatibility with old code.

### Error Codes

- [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A host memory allocation has failed.
- [VK\_ERROR\_OUT\_OF\_DEVICE\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A device memory allocation has failed.
- [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) Initialization of an object could not be completed for implementation-specific reasons.
- [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The logical or physical device has been lost. See [Lost Device](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-lost-device).
- [VK\_ERROR\_MEMORY\_MAP\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) Mapping of a memory object has failed.
- [VK\_ERROR\_LAYER\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A requested layer is not present or could not be loaded.
- [VK\_ERROR\_EXTENSION\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A requested extension is not supported.
- [VK\_ERROR\_FEATURE\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A requested feature is not supported.
- [VK\_ERROR\_INCOMPATIBLE\_DRIVER](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The requested version of Vulkan is not supported by the driver or is otherwise incompatible for implementation-specific reasons.
- [VK\_ERROR\_TOO\_MANY\_OBJECTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) Too many objects of the type have already been created.
- [VK\_ERROR\_FORMAT\_NOT\_SUPPORTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A requested format is not supported on this device.
- [VK\_ERROR\_FRAGMENTED\_POOL](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A pool allocation has failed due to fragmentation of the pool’s memory. This **must** only be returned if no attempt to allocate host or device memory was made to accommodate the new allocation. This **should** be returned in preference to [VK\_ERROR\_OUT\_OF\_POOL\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), but only if the implementation is certain that the pool allocation failure was due to fragmentation.
- [VK\_ERROR\_SURFACE\_LOST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A surface is no longer available.
- [VK\_ERROR\_NATIVE\_WINDOW\_IN\_USE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The requested window is already in use by Vulkan or another API in a manner which prevents it from being used again.
- [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A surface has changed in such a way that it is no longer compatible with the swapchain, and further presentation requests using the swapchain will fail. Applications **must** query the new surface properties and recreate their swapchain if they wish to continue presenting to the surface.
- [VK\_ERROR\_INCOMPATIBLE\_DISPLAY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The display used by a swapchain does not use the same presentable image layout, or is incompatible in a way that prevents sharing an image.
- [VK\_ERROR\_INVALID\_SHADER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) One or more shaders failed to compile or link. More details are reported back to the application via `VK_EXT_debug_report` if enabled.
- [VK\_ERROR\_OUT\_OF\_POOL\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A pool memory allocation has failed. This **must** only be returned if no attempt to allocate host or device memory was made to accommodate the new allocation. If the failure was definitely due to fragmentation of the pool, [VK\_ERROR\_FRAGMENTED\_POOL](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **should** be returned instead.
- [VK\_ERROR\_INVALID\_EXTERNAL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) An external handle is not a valid handle of the specified type.
- [VK\_ERROR\_FRAGMENTATION](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A descriptor pool creation has failed due to fragmentation.
- [VK\_ERROR\_INVALID\_DEVICE\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A buffer creation failed because the requested address is not available.
- [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A buffer creation or memory allocation failed because the requested address is not available. A shader group handle assignment failed because the requested shader group handle information is no longer valid.
- [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) An operation on a swapchain created with [VK\_FULL\_SCREEN\_EXCLUSIVE\_APPLICATION\_CONTROLLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html) failed as it did not have exclusive full-screen access. This **may** occur due to implementation-dependent reasons, outside of the application’s control.
- [VK\_ERROR\_PRESENT\_TIMING\_QUEUE\_FULL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A present operation on a swapchain created with [VK\_SWAPCHAIN\_CREATE\_PRESENT\_TIMING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) failed due to insufficient space in the swapchain’s internal results queue to hold requested present timing data.
- [VK\_ERROR\_VALIDATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A command failed because invalid usage was detected by the implementation or a validation layer. This **may** result in the command not being dispatched to the ICD.
- [VK\_ERROR\_INCOMPATIBLE\_APPLICATION\_DRIVER\_STATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The provided application driver state data is not compatible with the physical device, for example due to corruption, integrity check failure, or other implementation-defined reasons.
- [VK\_ERROR\_COMPRESSION\_EXHAUSTED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) An image creation failed because internal resources required for compression are exhausted. This **must** only be returned when fixed-rate compression is requested.
- [VK\_ERROR\_IMAGE\_USAGE\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The requested [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html) are not supported.
- [VK\_ERROR\_VIDEO\_PICTURE\_LAYOUT\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The requested video picture layout is not supported.
- [VK\_ERROR\_VIDEO\_PROFILE\_OPERATION\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) A video profile operation specified via [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)::`videoCodecOperation` is not supported.
- [VK\_ERROR\_VIDEO\_PROFILE\_FORMAT\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) Format parameters in a requested [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) chain are not supported.
- [VK\_ERROR\_VIDEO\_PROFILE\_CODEC\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) Codec-specific parameters in a requested [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) chain are not supported.
- [VK\_ERROR\_VIDEO\_STD\_VERSION\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The specified video Std header version is not supported.
- [VK\_ERROR\_INVALID\_VIDEO\_STD\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The specified Video Std parameters do not adhere to the syntactic or semantic requirements of the used video compression standard, or values derived from parameters according to the rules defined by the used video compression standard do not adhere to the capabilities of the video compression standard or the implementation.
- [VK\_ERROR\_NOT\_PERMITTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The driver implementation has denied a request to acquire a priority above the default priority ([VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)) because the application does not have sufficient privileges.
- [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) The application did not provide enough space to return all the required data.
- [VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) An unknown error has occurred; either the application has provided invalid input, or an implementation failure has occurred.

If a command returns a runtime error, unless otherwise specified any output parameters will have [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) contents, except that if the output parameter is a structure with `sType` and `pNext` fields, those fields will be unmodified. Any structures chained from `pNext` will also have [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) contents, except that `sType` and `pNext` will be unmodified.

`VK_ERROR_OUT_OF_*_MEMORY` errors do not modify any currently existing Vulkan objects. Objects that have already been successfully created **can** still be used by the application.

> As a general rule, `Free`, `Release`, and `Reset` commands do not return [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), while any other command with a return code **may** return it. Any exceptions from this rule are described for those commands.

[VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned by an implementation when an unexpected error occurs that cannot be attributed to valid behavior of the application and implementation. Under these conditions, it **may** be returned from any command returning a [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> [VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is not expected to ever be returned if the application behavior is valid, and if the implementation is bug-free. If [VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned, the application should be checked against the latest validation layers to verify correct behavior as much as possible. If no issues are identified it could be an implementation issue, and the implementor should be contacted for support.

Any command returning a [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **may** return [VK\_ERROR\_VALIDATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if a violation of valid usage is detected.

Unless otherwise noted, if an implementation encounters conflicting conditions such that both a runtime error and a status success code such as [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) would be returned, reporting of the runtime error **should** take precedence.

Performance-critical commands generally do not have return codes. If a runtime error occurs in such commands, the implementation will defer reporting the error until a specified point. For commands that record into command buffers (`vkCmd*`) runtime errors are reported by `vkEndCommandBuffer`.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBindMemoryStatus](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindMemoryStatus.html), [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)
