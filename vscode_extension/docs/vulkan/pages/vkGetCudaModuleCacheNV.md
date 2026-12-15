[**vkGetCudaModuleCacheNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCudaModuleCacheNV.html) — Get CUDA module cache

To get the CUDA module cache call:

```c
// Provided by VK_NV_cuda_kernel_launch
VkResult vkGetCudaModuleCacheNV(
    VkDevice device,
    VkCudaModuleNV module,
    size_t* pCacheSize,
    void* pCacheData);
```

## Parameters

- `device` is the logical device that destroys the Function.
- `module` is the CUDA module.
- `pCacheSize` is a pointer containing the amount of bytes to be copied in `pCacheData`.
- `pCacheData` is a pointer to a buffer in which to copy the binary cache.

## Description

If `pCacheData` is `NULL`, then the size of the binary cache, in bytes, is returned in `pCacheSize`. Otherwise, `pCacheSize` **must** point to a variable set by the application to the size of the buffer, in bytes, pointed to by `pCacheData`, and on return the variable is overwritten with the amount of data actually written to `pCacheData`. If `pCacheSize` is less than the size of the binary shader code, nothing is written to `pCacheData`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

The returned cache **may** then be used later for further initialization of the CUDA module, by sending this cache *instead* of the PTX code when using [vkCreateCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html).

> Using the binary cache instead of the original PTX code **should** significantly speed up initialization of the CUDA module, given that the whole compilation and validation will not be necessary.
>
> As with [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html), the binary cache depends on the specific implementation. The application **must** assume the cache upload might fail in many circumstances and thus **may** have to get ready for falling back to the original PTX code if necessary. Most often, the cache **may** succeed if the same device driver and architecture is used between the cache generation from PTX and the use of this cache. In the event of a new driver version or if using a different device architecture, this cache **may** become invalid.

> This query does not behave consistently with the behavior described in [Opaque Binary Data Results](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-binaryresults), for historical reasons.
>
> If the amount of data available is larger than the passed `pCacheSize`, the query returns a [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) success status instead of a [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error status.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
