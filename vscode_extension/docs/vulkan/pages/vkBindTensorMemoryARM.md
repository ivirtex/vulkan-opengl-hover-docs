[**vkBindTensorMemoryARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindTensorMemoryARM.html) — Bind device memory to tensor objects

To attach memory to tensor objects, call:

```c
// Provided by VK_ARM_tensors
VkResult vkBindTensorMemoryARM(
    VkDevice device,
    uint32_t bindInfoCount,
    const VkBindTensorMemoryInfoARM* pBindInfos);
```

## Parameters

- `device` is the logical device that owns the buffers and memory.
- `bindInfoCount` is the number of elements in `pBindInfos`.
- `pBindInfos` is a pointer to an array of structures of type [VkBindTensorMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTensorMemoryInfoARM.html), describing tensors and memory to bind.

## Description

On some implementations, it **may** be more efficient to batch memory bindings into a single command.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkBindTensorMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTensorMemoryInfoARM.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
