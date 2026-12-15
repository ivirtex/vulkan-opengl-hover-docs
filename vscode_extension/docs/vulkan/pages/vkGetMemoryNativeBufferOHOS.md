[**vkGetMemoryNativeBufferOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryNativeBufferOHOS.html) — Obtain an OH_NativeBuffer object

To obtain an OH\_NativeBuffer object, call:

```c
// Provided by VK_OHOS_external_memory
VkResult vkGetMemoryNativeBufferOHOS(
    VkDevice device,
    const VkMemoryGetNativeBufferInfoOHOS* pInfo,
    struct OH_NativeBuffer** pBuffer);
```

## Parameters

- `device` is a valid Vulkan device object.
- `pInfo` is a pointer pointing to a `VkMemoryGetNativeBufferInfoOHOS` structure.
- `pBuffer` is a pointer to a [OH\_NativeBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/OH_NativeBuffer.html) object.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryGetNativeBufferInfoOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetNativeBufferInfoOHOS.html)
