[**vkGetApplicationDriverStateDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetApplicationDriverStateDataNV.html) — Retrieve application driver state data

To retrieve an opaque blob representing per-application driver state, call:

```c
// Provided by VK_NV_application_driver_state
VkResult vkGetApplicationDriverStateDataNV(
    VkPhysicalDevice physicalDevice,
    size_t* pDataSize,
    void* pData);
```

## Parameters

- `physicalDevice` is the physical device to query application driver state for.
- `pDataSize` is a pointer to a `size_t` value related to the amount of data in the application driver state, as described below.
- `pData` is either `NULL` or a pointer to a buffer.

## Description

If `pData` is `NULL`, then the size of the data, in bytes, that is required to store the application driver state is returned in `pDataSize`. Otherwise, `pDataSize` **must** contain the size of the buffer, in bytes, pointed to by `pData`, and on return `pDataSize` is overwritten with the size of the data, in bytes, that is required to store the application driver state. If `pDataSize` is less than the size that is required to store the data, nothing is written to `pData` and [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

### Valid Usage

- The [`applicationDriverState`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-applicationDriverState) feature **must** be supported by `physicalDevice`

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_FEATURE_NOT_PRESENT`, `VK_ERROR_NOT_ENOUGH_SPACE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_application\_driver\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_application_driver_state.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
