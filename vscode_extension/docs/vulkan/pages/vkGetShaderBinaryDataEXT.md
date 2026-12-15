[**vkGetShaderBinaryDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderBinaryDataEXT.html) — Get the binary shader code from a shader object

Binary shader code **can** be retrieved from a shader object using the command:

```c
// Provided by VK_EXT_shader_object
VkResult vkGetShaderBinaryDataEXT(
    VkDevice device,
    VkShaderEXT shader,
    size_t* pDataSize,
    void* pData);
```

## Parameters

- `device` is the logical device that the shader object was created from.
- `shader` is the shader object to retrieve binary shader code from.
- `pDataSize` is a pointer to a `size_t` value related to the size of the binary shader code, as described below.
- `pData` is either `NULL` or a pointer to a buffer.

## Description

If `pData` is `NULL`, then the size of the binary shader code of the shader object, in bytes, is returned in `pDataSize`. Otherwise, `pDataSize` **must** point to a variable set by the application to the size of the buffer, in bytes, pointed to by `pData`, and on return the variable is overwritten with the amount of data actually written to `pData`. If `pDataSize` is less than the size of the binary shader code, nothing is written to `pData`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> The behavior of this command when `pDataSize` is too small differs from how some other getter-type commands work in Vulkan. Because shader binary data is only usable in its entirety, it would never be useful for the implementation to return partial data. Because of this, nothing is written to `pData` unless `pDataSize` is large enough to fit the data in its entirety.
>
> This behavior is not consistent with the behavior described in [Opaque Binary Data Results](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-binaryresults), for historical reasons.
>
> If the amount of data available is larger than the passed `pDataSize`, the query returns a [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) success status instead of a [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error status.

Binary shader code retrieved using `vkGetShaderBinaryDataEXT` **can** be passed to a subsequent call to [vkCreateShadersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShadersEXT.html) on a compatible physical device by specifying [VK\_SHADER\_CODE\_TYPE\_BINARY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html) in the `codeType` member of `VkShaderCreateInfoEXT`.

The shader code returned by repeated calls to this function with the same `VkShaderEXT` is guaranteed to be invariant for the lifetime of the `VkShaderEXT` object.

### Valid Usage

- The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature **must** be enabled
- If `pData` is not `NULL`, it **must** be aligned to `16` bytes

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html)
