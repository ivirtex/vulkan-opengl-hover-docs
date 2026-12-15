[**vkGetDeviceImageSubresourceLayout**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSubresourceLayout.html) — Retrieve information about an image subresource without an image object

To query the memory layout of an image subresource, without an image object, call:

```c
// Provided by VK_VERSION_1_4
void vkGetDeviceImageSubresourceLayout(
    VkDevice device,
    const VkDeviceImageSubresourceInfo* pInfo,
    VkSubresourceLayout2* pLayout);
```

```c
// Provided by VK_KHR_maintenance5
// Equivalent to vkGetDeviceImageSubresourceLayout
void vkGetDeviceImageSubresourceLayoutKHR(
    VkDevice device,
    const VkDeviceImageSubresourceInfo* pInfo,
    VkSubresourceLayout2* pLayout);
```

## Parameters

- `device` is the logical device that owns the image.
- `pInfo` is a pointer to a [VkDeviceImageSubresourceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageSubresourceInfo.html) structure containing parameters required for the subresource layout query.
- `pLayout` is a pointer to a [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html) structure in which the layout is returned.

## Description

`vkGetDeviceImageSubresourceLayout` behaves similarly to [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html), but uses a [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) structure to specify the image rather than a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object.

## See Also

[VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceImageSubresourceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageSubresourceInfo.html), [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html)
