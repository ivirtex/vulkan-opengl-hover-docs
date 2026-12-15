[**vkGetTensorOpaqueCaptureDataARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorOpaqueCaptureDataARM.html) — Get tensor opaque capture descriptor data for descriptor heap replay

To get the opaque capture descriptor data for tensors, call:

```c
// Provided by VK_EXT_descriptor_heap with VK_ARM_tensors
VkResult vkGetTensorOpaqueCaptureDataARM(
    VkDevice device,
    uint32_t tensorCount,
    const VkTensorARM* pTensors,
    VkHostAddressRangeEXT* pDatas);
```

## Parameters

- `device` is the logical device that gets the data.
- `tensorCount` is the number of tensors to retrieve data from.
- `pTensors` is a pointer to an array of [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html) objects to retrieve the opaque capture data from.
- `pDatas` is a pointer to an array of [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html) structures defining the host address ranges where each tensor’s opaque capture data will be written.

### Valid Usage

- The [`descriptorHeapCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeapCaptureReplay) feature **must** be enabled
- The `size` member of each element of `pDatas` **must** be equal to [`tensorCaptureReplayOpaqueDataSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-tensorCaptureReplayOpaqueDataSize)
- If `device` was created with multiple physical devices, then the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled
- Each element of `pTensors` **must** have been created with [VK\_TENSOR\_CREATE\_DESCRIPTOR\_HEAP\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html) set in [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html)::`flags`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html)
