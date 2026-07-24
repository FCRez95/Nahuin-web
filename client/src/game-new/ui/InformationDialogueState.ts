import type {
  InformationDialogue,
  InformationDialogueTopic
} from "../../shared/types";

export class InformationDialogueState {
  private information?: InformationDialogue;
  private selectedId?: string;
  private parentId?: string;

  reset(information: InformationDialogue) {
    const firstRoot = information.topics.find((topic) => !topic.parentTopicId);
    if (!firstRoot) {
      this.clear();
      return false;
    }
    this.information = information;
    this.selectedId = firstRoot.topicId;
    this.parentId = undefined;
    return true;
  }

  clear() {
    this.information = undefined;
    this.selectedId = undefined;
    this.parentId = undefined;
  }

  select(topicId: string) {
    const topic = this.information?.topics.find((candidate) => candidate.topicId === topicId);
    if (!topic) return false;
    this.selectedId = topic.topicId;
    if (
      !topic.parentTopicId &&
      this.information?.topics.some((candidate) => candidate.parentTopicId === topic.topicId)
    ) {
      this.parentId = topic.topicId;
    }
    return true;
  }

  backToRoots() {
    if (!this.parentId) return false;
    this.selectedId = this.parentId;
    this.parentId = undefined;
    return true;
  }

  selectedTopic(): InformationDialogueTopic | undefined {
    return this.information?.topics.find((topic) => topic.topicId === this.selectedId);
  }

  visibleTopics() {
    if (!this.information) return [];
    return this.parentId
      ? this.information.topics.filter((topic) => topic.parentTopicId === this.parentId)
      : this.information.topics.filter((topic) => !topic.parentTopicId);
  }

  activeParentTopicId() {
    return this.parentId;
  }
}
