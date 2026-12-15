[**vkRestoreApplicationDriverStateNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkRestoreApplicationDriverStateNV.html) — Restore previously captured application driver state

To restore previously captured driver state to a physical device, call:

```c
// Provided by VK_NV_application_driver_state
VkResult vkRestoreApplicationDriverStateNV(
    VkPhysicalDevice physicalDevice,
    const VkApplicationDriverStateRestoreInfoNV* pRestoreInfo);
```

## Parameters

- `physicalDevice` is the physical device to restore driver state to.
- `pRestoreInfo` is a pointer to a [VkApplicationDriverStateRestoreInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationDriverStateRestoreInfoNV.html) structure containing the driver state data to restore.

## Description

This command **must** not be called after any call to [vkCreateDevice](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDevice.html) for `physicalDevice`. This command **must** not be called more than once per physical device per instance lifetime.

### Valid Usage

- The [`applicationDriverState`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-applicationDriverState) feature **must** be supported by `physicalDevice`
- [vkCreateDevice](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDevice.html) **must** not have been previously called with `physicalDevice` within the same [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
- `vkRestoreApplicationDriverStateNV` **must** not have been previously called with `physicalDevice` within the same [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
- If `pRestoreInfo->pname`:restoreDataSize is greater than zero, `pRestoreInfo->pname`:pRestoreData **must** not be `NULL`

### Host Synchronization

- Host access to `physicalDevice` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_FEATURE_NOT_PRESENT`, `VK_ERROR_INCOMPATIBLE_APPLICATION_DRIVER_STATE_NV`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_application\_driver\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_application_driver_state.html), [VkApplicationDriverStateRestoreInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationDriverStateRestoreInfoNV.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
