[**vkGetScreenBufferPropertiesQNX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetScreenBufferPropertiesQNX.html) — Get Properties of External Memory QNX Screen Buffers

To determine the memory parameters to use when importing a QNX Screen buffer, call:

```c
// Provided by VK_QNX_external_memory_screen_buffer
VkResult vkGetScreenBufferPropertiesQNX(
    VkDevice device,
    const struct _screen_buffer* buffer,
    VkScreenBufferPropertiesQNX* pProperties);
```

## Parameters

- `device` is the logical device that will be importing `buffer`.
- `buffer` is the QNX Screen buffer which will be imported.
- `pProperties` is a pointer to a [VkScreenBufferPropertiesQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenBufferPropertiesQNX.html) structure in which the properties of `buffer` are returned.

### Valid Usage

- `buffer` **must** be a [valid QNX Screen buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-screen-buffer-validity)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE_KHR`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_QNX\_external\_memory\_screen\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QNX_external_memory_screen_buffer.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkScreenBufferPropertiesQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenBufferPropertiesQNX.html)
