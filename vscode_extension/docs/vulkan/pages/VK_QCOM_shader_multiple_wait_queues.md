[**VK_QCOM_shader_multiple_wait_queues**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_shader_multiple_wait_queues.html) — device extension

## Description

This extension adds a new loop control hint to the SPIR-V execution environment, instructing the compiler that it should use multiple wait queues to optimize a loop.

This can improve performance for loops that have high latency instructions such as for `VK_KHR_cooperative_matrix` operations, by allowing the compiler to issue instructions for future iterations while waiting for the current iteration to complete.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderMultipleWaitQueuesFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderMultipleWaitQueuesFeaturesQCOM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM.html)

## New Enum Constants

- `VK_QCOM_SHADER_MULTIPLE_WAIT_QUEUES_EXTENSION_NAME`
- `VK_QCOM_SHADER_MULTIPLE_WAIT_QUEUES_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_MULTIPLE\_WAIT\_QUEUES\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_MULTIPLE\_WAIT\_QUEUES\_PROPERTIES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
