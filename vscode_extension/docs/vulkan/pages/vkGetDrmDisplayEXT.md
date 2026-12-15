[**vkGetDrmDisplayEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDrmDisplayEXT.html) — Query the VkDisplayKHR corresponding to a DRM connector ID

Before acquiring a display from the DRM interface, the caller may want to select a specific `VkDisplayKHR` handle by identifying it using a `connectorId`. To do so, call:

```c
// Provided by VK_EXT_acquire_drm_display
VkResult vkGetDrmDisplayEXT(
    VkPhysicalDevice physicalDevice,
    int32_t drmFd,
    uint32_t connectorId,
    VkDisplayKHR* display);
```

## Parameters

- `physicalDevice` is the physical device to query the display from.
- `drmFd` is the DRM primary file descriptor.
- `connectorId` is the identifier of the specified DRM connector.
- `pDisplay` is a pointer to a [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html) handle where the display is returned.

## Description

If there is no [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html) corresponding to the `connectorId` on the `physicalDevice`, the returned `display` will be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). The provided `drmFd` **must** correspond to the one owned by the `physicalDevice`. If not, the error code [VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned. Mast⁠er permissions are not required, because the file descriptor is just used for information gathering purposes. The given `connectorId` **must** be a resource owned by the provided `drmFd`. If not, the error code [VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned. If any error is encountered during the identification of the display, the call **must** return the error code [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_acquire\_drm\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_acquire_drm_display.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
