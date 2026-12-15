[**vkGetNativeBufferPropertiesOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetNativeBufferPropertiesOHOS.html) — Obtain the properties of an OH_NativeBuffer Object

To determine the memory parameters to use when importing an Open Harmony OS native buffer:

```c
// Provided by VK_OHOS_external_memory
VkResult vkGetNativeBufferPropertiesOHOS(
    VkDevice device,
    const struct OH_NativeBuffer* buffer,
    VkNativeBufferPropertiesOHOS* pProperties);
```

## Parameters

- `device` is the logical device that will be importing `buffer`.
- `buffer` is the [OH\_NativeBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/OH_NativeBuffer.html) object specifying the buffer for which its properties are to be queried.
- `pProperties` is a pointer to a [VkNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferPropertiesOHOS.html) structure in which the properties of `buffer` are returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferPropertiesOHOS.html)
