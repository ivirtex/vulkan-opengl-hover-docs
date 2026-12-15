[**vkEnumerateInstanceVersion**](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html) — Query instance-level version before instance creation

To query the version of instance-level functionality supported by the implementation, call:

```c
// Provided by VK_VERSION_1_1
VkResult vkEnumerateInstanceVersion(
    uint32_t* pApiVersion);
```

## Parameters

- `pApiVersion` is a pointer to a `uint32_t`, which is the version of Vulkan supported by instance-level functionality, encoded as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-coreversions-versionnumbers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-coreversions-versionnumbers).

## Description

> The intended behavior of [vkEnumerateInstanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html) is that an implementation **should** not need to perform memory allocations and **should** unconditionally return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). The loader, and any enabled layers, **may** return [VK\_ERROR\_OUT\_OF\_HOST\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) in the case of a failed memory allocation.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html)
