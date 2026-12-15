[**VkSharingMode**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) — Buffer and image sharing modes

Buffer and image objects are created with a *sharing mode* controlling how they **can** be accessed from queues. The supported sharing modes are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkSharingMode {
    VK_SHARING_MODE_EXCLUSIVE = 0,
    VK_SHARING_MODE_CONCURRENT = 1,
} VkSharingMode;
```

## Description

- [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) specifies that access to any range or image subresource of the object will be exclusive to a single queue family at a time.
- [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) specifies that concurrent access to any range or image subresource of the object from multiple queue families is supported.

> [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) **may** result in lower performance access to the buffer or image than [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html).

Ranges of buffers and image subresources of image objects created using [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) **must** only be accessed by queues in the queue family that has *ownership* of the resource. Upon creation, such resources are not owned by any queue family; ownership is implicitly acquired upon first use within a queue. Once a resource using [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) is owned by some queue family, unless the [`maintenance9`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance9) feature is enabled, the application **must** perform a [queue family ownership transfer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers) if it wishes to make the memory contents of a range or image subresource accessible to a different queue family. [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) resources that are already owned by a queue family **may** be acquired by a different queue family without a queue family ownership transfer, but unless the [`maintenance9`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance9) feature is enabled, their contents become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

If the [`maintenance9`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance9) feature is enabled, the contents of buffer resources, and of linear image resources (i.e., those created with `tiling` set to [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)) are always preserved when they are implicitly acquired by a different queue family on the same logical device (i.e., neither queue family is [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) or [VK\_QUEUE\_FAMILY\_EXTERNAL](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL.html)). This means that whenever the [`maintenance9`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance9) feature is enabled, explicit queue family ownership transfers of buffer and linear image resources between different queue families on the same logical device are **optional**.

Additionally, if the [`maintenance9`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance9) feature is enabled, the contents of some optimal image resources (i.e., those created with [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)) are always preserved when they are implicitly acquired by a different queue family on the same logical device (i.e., neither queue family is [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) or [VK\_QUEUE\_FAMILY\_EXTERNAL](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL.html)). This applies only to optimal images that are being implicitly acquired by a queue family whose index bit is set in the current queue family’s [VkQueueFamilyOwnershipTransferPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyOwnershipTransferPropertiesKHR.html)::`optimalImageTransferToQueueFamilies`, and that were created without any of the following bits set in `usage`:

- [VK\_IMAGE\_USAGE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- [VK\_IMAGE\_USAGE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- [VK\_IMAGE\_USAGE\_TRANSIENT\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- [VK\_IMAGE\_USAGE\_INPUT\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- [VK\_IMAGE\_USAGE\_ATTACHMENT\_FEEDBACK\_LOOP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- [VK\_IMAGE\_USAGE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)

This means that whenever the [`maintenance9`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance9) feature is enabled, explicit queue family ownership transfers of such image resources between such combinations of queue families are **optional**. For all other optimal images and/or combinations of queue families, the application **must** still perform an explicit queue family ownership transfer if it wishes to make the memory contents of an optimal image subresource already owned by a queue family accessible to a different queue family.

> Applications are allowed to perform explicit queue family ownership transfers in circumstances where they are not required, but there is no functional nor performance advantage in doing so. Performing explicit transfers in such cases remains supported for backward compatibility and is not recommended for new applications.

> Before being used on the first queue, images still require a [layout transition](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-layouts) from these layouts:
>
> - [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
> - [VK\_IMAGE\_LAYOUT\_PREINITIALIZED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
> - [VK\_IMAGE\_LAYOUT\_ZERO\_INITIALIZED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

A queue family **can** take ownership of an image subresource, tensor subresource, or buffer range of a resource created with [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), without an ownership transfer, in the same way as for a resource that was just created; however, taking ownership in this way has the effect that the contents of the image subresource or buffer range are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

Ranges of buffers, tensor subresources of tensor objects, and image subresources of image objects created using [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) **must** only be accessed by queues from the queue families specified through the `queueFamilyIndexCount` and `pQueueFamilyIndices` members of the corresponding create info structures.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html), [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html), [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html)
