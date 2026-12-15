[**vkGetImageOpaqueCaptureDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageOpaqueCaptureDataEXT.html) — Get image opaque capture descriptor data for descriptor heap replay

To get the opaque capture descriptor data for images, call:

```c
// Provided by VK_EXT_descriptor_heap
VkResult vkGetImageOpaqueCaptureDataEXT(
    VkDevice device,
    uint32_t imageCount,
    const VkImage* pImages,
    VkHostAddressRangeEXT* pDatas);
```

## Parameters

- `device` is the logical device that gets the data.
- `imageCount` is the number of images to retrieve data from.
- `pImages` is a pointer to an array of [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) objects to retrieve the opaque capture data from.
- `pDatas` is a pointer to an array of [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html) structures defining the host address ranges where each image’s opaque capture data will be written.

### Valid Usage

- The [`descriptorHeapCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeapCaptureReplay) feature **must** be enabled
- The `size` member of each element of `pDatas` **must** be equal to [`imageCaptureReplayOpaqueDataSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-imageCaptureReplayOpaqueDataSize)
- If `device` was created with multiple physical devices, then the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled
- Each element of `pImages` **must** have been created with [VK\_IMAGE\_CREATE\_DESCRIPTOR\_HEAP\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`flags`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html)
