[**vkGetShaderInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderInfoAMD.html) — Get information about a shader in a pipeline

Information about a particular shader that has been compiled as part of a pipeline object can be extracted by calling:

```c
// Provided by VK_AMD_shader_info
VkResult vkGetShaderInfoAMD(
    VkDevice device,
    VkPipeline pipeline,
    VkShaderStageFlagBits shaderStage,
    VkShaderInfoTypeAMD infoType,
    size_t* pInfoSize,
    void* pInfo);
```

## Parameters

- `device` is the device that created `pipeline`.
- `pipeline` is the target of the query.
- `shaderStage` is a [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifying the particular shader within the pipeline about which information is being queried.
- `infoType` describes what kind of information is being queried.
- `pInfoSize` is a pointer to a value related to the amount of data the query returns, as described below.
- `pInfo` is either `NULL` or a pointer to a buffer.

## Description

If `pInfo` is `NULL`, then the maximum size of the information that **can** be retrieved about the shader, in bytes, is returned in `pInfoSize`. Otherwise, `pInfoSize` **must** point to a variable set by the application to the size of the buffer, in bytes, pointed to by `pInfo`, and on return the variable is overwritten with the amount of data actually written to `pInfo`. If `pInfoSize` is less than the maximum size that **can** be retrieved by the pipeline cache, then at most `pInfoSize` bytes will be written to `pInfo`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned, instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all required of the pipeline cache was returned.

Not all information is available for every shader and implementations may not support all kinds of information for any shader. When a certain type of information is unavailable, the function returns [VK\_ERROR\_FEATURE\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

If information is successfully and fully queried, the function will return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

For `infoType` [VK\_SHADER\_INFO\_TYPE\_STATISTICS\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html), a `VkShaderStatisticsInfoAMD` structure will be written to the buffer pointed to by `pInfo`. This structure will be populated with statistics regarding the physical device resources used by that shader along with other miscellaneous information and is described in further detail below.

For `infoType` [VK\_SHADER\_INFO\_TYPE\_DISASSEMBLY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html), `pInfo` is a pointer to a null-terminated UTF-8 string containing human-readable disassembly. The exact formatting and contents of the disassembly string are vendor-specific.

The formatting and contents of all other types of information, including `infoType` [VK\_SHADER\_INFO\_TYPE\_BINARY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html), are left to the vendor and are not further specified by this extension.

> This query does not behave consistently with the behavior described in [Opaque Binary Data Results](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-binaryresults), for historical reasons.
>
> If the amount of data available is larger than the passed `pInfoSize`, the query returns up to the size of the passed buffer, and signals overflow with a [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) success status instead of returning a [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error status.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_FEATURE_NOT_PRESENT`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_shader\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_shader_info.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkShaderInfoTypeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html), [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
