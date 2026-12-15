[**vkGetTensorOpaqueCaptureDescriptorDataARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorOpaqueCaptureDescriptorDataARM.html) — Get tensor opaque capture descriptor data

To get the opaque capture descriptor data for a tensor, call:

```c
// Provided by VK_EXT_descriptor_buffer with VK_ARM_tensors
VkResult vkGetTensorOpaqueCaptureDescriptorDataARM(
    VkDevice device,
    const VkTensorCaptureDescriptorDataInfoARM* pInfo,
    void* pData);
```

## Parameters

- `device` is the logical device that gets the data.
- `pInfo` is a pointer to a [VkTensorCaptureDescriptorDataInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCaptureDescriptorDataInfoARM.html) structure specifying the tensor.
- `pData` is a pointer to a user-allocated buffer where the data will be written.

### Valid Usage

- The [`descriptorBufferCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorBufferCaptureReplay) and [`descriptorBufferTensorDescriptors`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorBufferTensorDescriptors) features **must** be enabled
- `pData` **must** point to a buffer that is at least [VkPhysicalDeviceDescriptorBufferTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferTensorPropertiesARM.html)::`tensorCaptureReplayDescriptorDataSize` bytes in size
- If `device` was created with multiple physical devices, then the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkTensorCaptureDescriptorDataInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCaptureDescriptorDataInfoARM.html)
