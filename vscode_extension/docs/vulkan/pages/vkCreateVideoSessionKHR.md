[**vkCreateVideoSessionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateVideoSessionKHR.html) — Creates a video session object

To create a video session object, call:

```c
// Provided by VK_KHR_video_queue
VkResult vkCreateVideoSessionKHR(
    VkDevice device,
    const VkVideoSessionCreateInfoKHR* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkVideoSessionKHR* pVideoSession);
```

## Parameters

- `device` is the logical device that creates the video session.
- `pCreateInfo` is a pointer to a [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html) structure containing parameters to be used to create the video session.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pVideoSession` is a pointer to a [VkVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionKHR.html) handle in which the resulting video session object is returned.

## Description

The resulting video session object is said to be created with the video codec operation specified in `pCreateInfo->pVideoProfile->videoCodecOperation`.

The name and version of the codec-specific Video Std header to be used with the video session is specified by the [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html) structure pointed to by `pCreateInfo->pStdHeaderVersion`. If a non-existent or unsupported Video Std header version is specified in `pCreateInfo->pStdHeaderVersion->specVersion`, then this command returns [VK\_ERROR\_VIDEO\_STD\_VERSION\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

Video session objects are created in *uninitialized* state. In order to transition the video session into *initial* state, the application **must** issue a [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html) command with [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html)::`flags` including [VK\_VIDEO\_CODING\_CONTROL\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html).

Video session objects also maintain the [state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-state-and-backing-store) of the DPB. The number of DPB slots usable with the created video session is specified in `pCreateInfo->maxDpbSlots`, and each slot is initially in the [inactive state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot-states).

Each [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) maintained by the created video session **can** refer to a [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) representing a video frame.

In addition, if the `videoCodecOperation` member of the [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) structure pointed to by `pCreateInfo->pVideoProfile` is [VK\_VIDEO\_CODEC\_OPERATION\_DECODE\_H264\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html) and the `pictureLayout` member of the [VkVideoDecodeH264ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264ProfileInfoKHR.html) structure provided in the [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)::`pNext` chain is not [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_PROGRESSIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html), then the created video session supports *interlaced* frames and each [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) maintained by the created video session **can** instead refer to separate top field and bottom field [reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) that together **can** represent a full video frame. In this case, it is up to the application, driven by the video content, whether it associates any individual DPB slot with separate top and/or bottom field pictures or a single picture representing a full frame.

The created video session **can** be used to perform video coding operations using video frames up to the maximum size specified in `pCreateInfo->maxCodedExtent`. The minimum frame size allowed is implicitly derived from [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html)::`minCodedExtent`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the video profile specified by `pCreateInfo->pVideoProfile`. Accordingly, the created video session is said to be created with a `minCodedExtent` equal to that.

In case of video session objects created with a video encode operation, implementations **may** return the [VK\_ERROR\_INVALID\_VIDEO\_STD\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error if any of the specified Video Std parameters do not adhere to the syntactic or semantic requirements of the used video compression standard, or if values derived from parameters according to the rules defined by the used video compression standard do not adhere to the capabilities of the video compression standard or the implementation.

> Applications **should** not rely on the [VK\_ERROR\_INVALID\_VIDEO\_STD\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error being returned by any command as a means to verify Video Std parameters, as implementations are not required to report the error in any specific set of cases.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_INVALID_VIDEO_STD_PARAMETERS_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`, `VK_ERROR_VIDEO_STD_VERSION_NOT_SUPPORTED_KHR`

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html), [VkVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionKHR.html)
