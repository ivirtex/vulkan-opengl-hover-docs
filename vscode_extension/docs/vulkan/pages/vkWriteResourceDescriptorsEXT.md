[**vkWriteResourceDescriptorsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteResourceDescriptorsEXT.html) — Write resource descriptors to memory

To write resource descriptors to memory, call:

```c
// Provided by VK_EXT_descriptor_heap
VkResult vkWriteResourceDescriptorsEXT(
    VkDevice device,
    uint32_t resourceCount,
    const VkResourceDescriptorInfoEXT* pResources,
    const VkHostAddressRangeEXT* pDescriptors);
```

## Parameters

- `device` is the logical device that the descriptors are for.
- `resourceCount` is the number of elements in `pResources` and `pDescriptors`.
- `pResources` is a pointer to an array of [VkResourceDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html) structures defining properties of the resource descriptors that will be written.
- `pDescriptors` is a pointer to an array of [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html) structures defining the host address ranges that will be written to for each descriptor.

## Description

Each descriptor will be written to `pDescriptors`\[i].address where i is the index of its create info in `pResources`.

If any image descriptor written by this command includes a [VkSamplerYcbcrConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversion.html), multiple descriptors will be written adjacent to each other for that descriptor, equal to [VkSamplerYcbcrConversionImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatProperties.html)::`combinedImageSamplerDescriptorCount` for the image or equal to [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`maxCombinedImageSamplerDescriptorCount` for an image with an [Android external format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-android-hardware-buffer-external-formats) .

If any image descriptor written by this command is for an image created with `flags` containing [VK\_IMAGE\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), multiple descriptors will be written adjacent to each other for that descriptor, equal to [VkSubsampledImageFormatPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubsampledImageFormatPropertiesEXT.html)::`subsampledImageDescriptorCount` for the image.

Descriptors using the same `type` and written using a fully identical [VkTexelBufferDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTexelBufferDescriptorInfoEXT.html) or [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) structure on the same [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) will always return the same bit pattern. If the [descriptorHeapCaptureReplay](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeapCaptureReplay) feature is enabled, this applies to any [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) created with identical parameters from the same [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html).

> Recreating the same buffer descriptor during replay of a prior capture requires that the device address is the same, which requires additional data to be captured and provided during replay when creating a buffer and allocating memory for it.

Image descriptors using the same `type` and written using a fully identical [VkImageDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDescriptorInfoEXT.html) other than [VkImageDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDescriptorInfoEXT.html)::`pView->image`, where image was successfully created with [VK\_IMAGE\_CREATE\_DESCRIPTOR\_HEAP\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) and a [VkOpaqueCaptureDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDataCreateInfoEXT.html) with data captured via [vkGetImageOpaqueCaptureDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageOpaqueCaptureDataEXT.html) from an image used previously, will write a descriptor with the same bit pattern if possible; if the same bit pattern cannot be generated, [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead.

Tensor descriptors using the same `type` and written using a fully identical [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html) other than [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html)::`tensor`, where tensor was successfully created with [VkOpaqueCaptureDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDataCreateInfoEXT.html) with [VK\_TENSOR\_CREATE\_DESCRIPTOR\_HEAP\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html) and a [VkOpaqueCaptureDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDataCreateInfoEXT.html) with data captured via [vkGetTensorOpaqueCaptureDataARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorOpaqueCaptureDataARM.html) from a tensor used previously, will write a descriptor with the same bit pattern if possible; if the same bit pattern cannot be generated, [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead.

> Image creation is sufficiently complex that it may not be possible to recreate all possible descriptors from an image during replay, even if the image itself was successfully recreated. The conditions for this happening will be largely the same as those which could cause allocating a buffer with the same device address during replay to fail. Replay tools are advised to recreate captured descriptors for an image immediately after recreating the image itself wherever possible. The same is true for tensors.

### Valid Usage

- The [`descriptorHeap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeap) feature **must** be enabled
- The `size` member of each element of `pDescriptors` **must** be greater than or equal to the value returned by [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html) with a `descriptorType` equal to `type`
- If any element of `pResources` specifies a [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) structure with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure without an [Android external format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-android-hardware-buffer-external-formats) in its `pNext` chain, the corresponding element of `pDescriptors` **must** have a `size` member that is greater than or equal to the product of the value returned by [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html) with a `descriptorType` equal to `type` and [VkSamplerYcbcrConversionImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatProperties.html)::`combinedImageSamplerDescriptorCount`, as queried from [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) with image format info equivalent to the image view the descriptor is being created for
- If any element of `pResources` specifies a [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) structure with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure with an [Android external format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-android-hardware-buffer-external-formats) in its `pNext` chain, the corresponding element of `pDescriptors` **must** have a `size` member that is greater than or equal to the product of the value returned by [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html) with a `descriptorType` equal to `type` and [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`maxCombinedImageSamplerDescriptorCount`
- If any element of `pResources` specifies a [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) structure with an `image` created with `flags` containing [VK\_IMAGE\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), the corresponding element of `pDescriptors` **must** have a `size` member that is greater than or equal to the product of the value returned by [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html) with a `descriptorType` equal to `type` and [VkSubsampledImageFormatPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubsampledImageFormatPropertiesEXT.html)::`subsampledImageDescriptorCount`, as queried from [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) with image format info equivalent to the image view the descriptor is being created for
- If any element of `pResources` specifies a [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) structure, `device` **must** support at least one queue family with one of the [VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), [VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), or [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capabilities
- If any element of `pResources` specifies a [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) structure, [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html)::`image` **must** have been created from `device`
- Each element of `pDescriptors` **must** specify a unique, non-overlapping address range

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html), [VkResourceDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html)
